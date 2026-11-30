package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/nlink-jp/gem-agent/internal/agent"
	"github.com/nlink-jp/gem-agent/internal/llm"
	"github.com/nlink-jp/gem-agent/internal/session"
	"github.com/nlink-jp/gem-agent/internal/tools"
)

// mcpAdvertiser decides which MCP tools the model is shown (ADR-0083).
// Every server's tools are registered; under [mcp].advertise =
// "on-request" only a loaded tool is advertised — loaded by the model
// through mcp_load (a whole server) or find_tools (single tools), or by
// the operator through [mcp].preload, a --allow grant naming the server
// or the tool, or /mcp load. A withheld tool (flagged by the librarian)
// is advertised to nobody whatever else says, and the same predicate
// refuses it at dispatch (ADR-0083 §1, §6).
//
// Loads staged by a tool are applied by the agent loop, not by the
// tool: a tool's Run is on its own goroutine and may be abandoned
// (ADR-0065), so a tool stages under its call id and the loop's
// AfterTool hook commits or discards the stage with the call's fate.
type mcpAdvertiser struct {
	mu        sync.Mutex
	onRequest bool
	// preload names servers advertised from the start, as configured or
	// sanitised; preloadTools names single tools a --allow grant named.
	preload      map[string]bool
	preloadTools map[string]bool
	// loadedServers and loadedTools are what the session has loaded;
	// owner maps a registered tool name to its server and present is
	// every server that registered tools — both rebuilt from the
	// inventory after every connect or reconnect.
	loadedServers map[string]bool
	loadedTools   map[string]bool
	withheld      map[string]string // registered name -> the librarian's reason
	owner         map[string]string
	present       map[string]bool
	pending       map[string]*pendingLoad // call id -> staged effect
	// dead remembers the ids of abandoned calls (a bounded ring): a
	// Run that stages after its call was abandoned finds its id here
	// and is dropped, instead of leaving an entry nobody reaps.
	dead     map[string]bool
	deadRing []string
	// log receives the mcp_advertise records a resumed session replays
	// (ADR-0083 §8); nil logs nothing.
	log agent.SessionLog
}

// pendingLoad is one tool call's staged effect.
type pendingLoad struct {
	servers  []string
	tools    []string
	withheld map[string]string
}

// mcpAdvertiseRecord is the transcript record of a committed load: what
// a resumed session re-advertises. Only what the load newly advertised
// is recorded, and only when it advertised something; withheld tools
// are deliberately absent — flags are not persisted (ADR-0083 §6).
type mcpAdvertiseRecord struct {
	Servers []string `json:"servers,omitempty"`
	Tools   []string `json:"tools,omitempty"`
}

const (
	// MCPLoadName is the built-in that advertises one server's tools.
	MCPLoadName = "mcp_load"
	// mcpAdvertiseKind is the transcript record kind of a committed load.
	mcpAdvertiseKind = "mcp_advertise"
	// catalogSentenceCap bounds the one-line description mcp_load
	// returns per tool, in runes.
	catalogSentenceCap = 160
	// deadRingSize bounds the abandoned-id memory.
	deadRingSize = 64
)

func newMCPAdvertiser(onRequest bool, preload []string, allow []string, log agent.SessionLog) *mcpAdvertiser {
	a := &mcpAdvertiser{onRequest: onRequest, preload: map[string]bool{}, preloadTools: map[string]bool{}, log: log, dead: map[string]bool{}}
	for _, name := range preload {
		if name = strings.TrimSpace(name); name != "" {
			a.preload[name] = true
		}
	}
	servers, toolNames := grantsFromAllow(allow)
	for _, name := range servers {
		a.preload[name] = true
	}
	for _, name := range toolNames {
		a.preloadTools[name] = true
	}
	a.reset()
	return a
}

// grantsFromAllow reads what a --allow grant names: mcp__<server>__* is
// the operator's declaration that this run needs the server, and
// mcp__<server>__<tool> that it needs that tool — either is advertised
// from the start, since a pipeline must not depend on the model
// remembering to load (ADR-0083 §7). Names are the sanitised ones the
// prefix carries; setInventory matches servers under either spelling
// and tools by their registered name.
func grantsFromAllow(patterns []string) (servers, toolNames []string) {
	for _, p := range patterns {
		p = strings.TrimSpace(p)
		rest, ok := strings.CutPrefix(p, "mcp__")
		if !ok {
			continue
		}
		if server, ok := strings.CutSuffix(rest, "__*"); ok {
			if server != "" && !strings.Contains(server, "__") {
				servers = append(servers, server)
			}
			continue
		}
		if server, tool, ok := strings.Cut(rest, "__"); ok && server != "" && tool != "" && tool != "*" {
			toolNames = append(toolNames, p)
		}
	}
	return servers, toolNames
}

// reset returns to the starting state: preloaded servers and tools only,
// nothing withheld, nothing staged.
func (a *mcpAdvertiser) reset() {
	a.loadedServers = map[string]bool{}
	a.loadedTools = map[string]bool{}
	a.withheld = map[string]string{}
	a.pending = map[string]*pendingLoad{}
	for name := range a.preload {
		a.loadedServers[name] = true
	}
	a.resolvePreload()
}

// resolvePreload marks present servers named by a preload under either
// spelling (the configured name, or the sanitised name a --allow pattern
// carries), and registered tools a --allow grant named.
func (a *mcpAdvertiser) resolvePreload() {
	for want := range a.preload {
		for server := range a.present {
			if want == server || want == sanitizeToolName(server) {
				a.loadedServers[server] = true
			}
		}
	}
	for name := range a.preloadTools {
		if _, ok := a.owner[name]; ok {
			a.loadedTools[name] = true
		}
	}
}

// Reset is /clear's: a cleared session starts unloaded, preloads aside,
// and its flags start over — they belong to the session that made them.
func (a *mcpAdvertiser) Reset() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.reset()
}

// setInventory rebuilds the tool→server map from what the servers
// registered, keeping only names the registry actually holds — the
// inventory also lists the names an exclusion removed, and those are
// not tools (ADR-0077). Loads survive by name across a reconnect
// (ADR-0083 §8): a server or tool that is still there stays loaded;
// the flags are cleared, because the descriptions may have changed
// and the next librarian call judges them again.
func (a *mcpAdvertiser) setInventory(inv mcpInventory, registered func(name string) bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.owner = map[string]string{}
	a.present = map[string]bool{}
	for server, names := range inv.registered {
		has := false
		for _, n := range names {
			if strings.HasPrefix(n, mcpToolPrefix(server)) && (registered == nil || registered(n)) {
				a.owner[n] = server
				has = true
			}
		}
		if has {
			a.present[server] = true
		}
	}
	a.withheld = map[string]string{}
	a.resolvePreload()
}

// Advertise is the agent's predicate (ADR-0083 §1): a built-in is always
// shown; a withheld MCP tool never; otherwise an MCP tool when
// everything is advertised, or its server or itself is loaded.
func (a *mcpAdvertiser) Advertise(name string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	server, isMCP := a.owner[name]
	if !isMCP {
		// Not a registered MCP tool: a built-in, or a name the
		// registry will refuse on its own.
		return !strings.HasPrefix(name, "mcp__") || !a.onRequest
	}
	if _, held := a.withheld[name]; held {
		return false
	}
	if !a.onRequest {
		return true
	}
	return a.loadedServers[server] || a.loadedTools[name]
}

// Stage records a tool call's effect under its id, to be applied by
// AfterTool when the loop accepts the call's result — the empty id
// included, which a caller outside the loop commits the same way. A
// stage arriving after its call was abandoned is dropped.
func (a *mcpAdvertiser) Stage(callID string, servers, toolNames []string, withheld map[string]string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.dead[callID] {
		return
	}
	a.pending[callID] = &pendingLoad{servers: servers, tools: toolNames, withheld: withheld}
}

// apply commits one staged effect and records what it newly advertised.
// Caller holds mu.
func (a *mcpAdvertiser) apply(p *pendingLoad, record bool) bool {
	changed := false
	rec := mcpAdvertiseRecord{}
	for _, s := range p.servers {
		if a.present[s] && !a.loadedServers[s] {
			a.loadedServers[s] = true
			rec.Servers = append(rec.Servers, s)
			changed = true
		}
	}
	for _, n := range p.tools {
		if _, ok := a.owner[n]; ok && !a.loadedTools[n] && !a.loadedServers[a.owner[n]] {
			a.loadedTools[n] = true
			rec.Tools = append(rec.Tools, n)
			changed = true
		}
	}
	for n, why := range p.withheld {
		if _, ok := a.owner[n]; ok {
			if _, held := a.withheld[n]; !held {
				changed = true
			}
			a.withheld[n] = why
		}
	}
	if record && a.log != nil && (len(rec.Servers) > 0 || len(rec.Tools) > 0) {
		_ = a.log.Log(mcpAdvertiseKind, rec)
	}
	return changed
}

// AfterTool is the agent's hook (ADR-0083 §3): the call's staged effect
// is committed when the loop accepted the result and discarded when the
// call was abandoned. Returns whether the declarations changed.
func (a *mcpAdvertiser) AfterTool(tc llm.ToolCall, abandoned bool) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	p, ok := a.pending[tc.ID]
	delete(a.pending, tc.ID)
	if abandoned {
		a.remember(tc.ID)
		return false
	}
	if !ok {
		return false
	}
	return a.apply(p, true)
}

// remember adds an abandoned call id to the bounded ring. Caller holds mu.
func (a *mcpAdvertiser) remember(id string) {
	if a.dead[id] {
		return
	}
	a.dead[id] = true
	a.deadRing = append(a.deadRing, id)
	if len(a.deadRing) > deadRingSize {
		delete(a.dead, a.deadRing[0])
		a.deadRing = a.deadRing[1:]
	}
}

// LoadServerNow advertises one server at the operator's request (/mcp
// load) — between turns, so applied at once. Unknown names are refused
// with the names that exist. The operator's load also lifts the
// librarian's flags on that server: it is the override ADR-0083 §6
// names.
func (a *mcpAdvertiser) LoadServerNow(server string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.present[server] {
		return a.unknownServer(server)
	}
	a.apply(&pendingLoad{servers: []string{server}}, true)
	for n, s := range a.owner {
		if s == server {
			delete(a.withheld, n)
		}
	}
	return nil
}

// replayLoads re-advertises what a transcript recorded (ADR-0083 §8),
// writing no new record — the transcript already holds the one being
// replayed. Names that are gone are returned, not skipped silently.
func (a *mcpAdvertiser) replayLoads(servers, toolNames []string) (loaded int, missing []string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := &pendingLoad{}
	for _, s := range servers {
		if a.present[s] {
			p.servers = append(p.servers, s)
			loaded++
		} else {
			missing = append(missing, s)
		}
	}
	for _, n := range toolNames {
		if _, ok := a.owner[n]; ok {
			p.tools = append(p.tools, n)
			loaded++
		} else {
			missing = append(missing, n)
		}
	}
	a.apply(p, false)
	return loaded, missing
}

func (a *mcpAdvertiser) unknownServer(server string) error {
	known := a.servers()
	if len(known) == 0 {
		return errors.New("no MCP server registered tools this session")
	}
	return fmt.Errorf("no MCP server named %q this session; the servers are: %s", server, strings.Join(known, ", "))
}

// servers lists the present servers, sorted. Caller holds mu.
func (a *mcpAdvertiser) servers() []string {
	var out []string
	for s := range a.present {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// Servers lists the present servers, sorted.
func (a *mcpAdvertiser) Servers() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.servers()
}

// ServerTools lists a server's registered tool names, sorted.
func (a *mcpAdvertiser) ServerTools(server string) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.serverTools(server)
}

func (a *mcpAdvertiser) serverTools(server string) []string {
	var names []string
	for n, s := range a.owner {
		if s == server {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return names
}

// Loaded reports whether the model has the server's tools.
func (a *mcpAdvertiser) Loaded(server string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return !a.onRequest || a.loadedServers[server]
}

// Status describes one server's advertisement for /mcp: "" under
// "all" (nothing to say), otherwise what of it the model can see.
func (a *mcpAdvertiser) Status(server string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.onRequest {
		if n := a.withheldCount(server); n > 0 {
			return fmt.Sprintf("%d withheld", n)
		}
		return ""
	}
	names := a.serverTools(server)
	loaded, held := 0, 0
	for _, n := range names {
		if _, h := a.withheld[n]; h {
			held++
			continue
		}
		if a.loadedServers[server] || a.loadedTools[n] {
			loaded++
		}
	}
	var parts []string
	switch {
	case loaded == 0:
		parts = append(parts, "not loaded")
	case loaded == len(names)-held:
		parts = append(parts, "loaded")
	default:
		parts = append(parts, fmt.Sprintf("%d of %d loaded", loaded, len(names)-held))
	}
	if held > 0 {
		parts = append(parts, fmt.Sprintf("%d withheld", held))
	}
	return strings.Join(parts, ", ")
}

func (a *mcpAdvertiser) withheldCount(server string) int {
	n := 0
	for name := range a.withheld {
		if a.owner[name] == server {
			n++
		}
	}
	return n
}

// WithheldTool is one librarian flag, for /mcp.
type WithheldTool struct{ Name, Why string }

// Withheld lists the flagged tools, sorted by name.
func (a *mcpAdvertiser) Withheld() []WithheldTool {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []WithheldTool
	for n, why := range a.withheld {
		out = append(out, WithheldTool{n, why})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Counts reports registered, advertised and withheld MCP tool counts
// (agent_info, ADR-0083 §8).
func (a *mcpAdvertiser) Counts() (registered, advertised, withheld int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for n, s := range a.owner {
		registered++
		if _, h := a.withheld[n]; h {
			withheld++
			continue
		}
		if !a.onRequest || a.loadedServers[s] || a.loadedTools[n] {
			advertised++
		}
	}
	return
}

// PromptLines renders the server list the system prompt carries under
// on-request (ADR-0083 §5): one line per present server with its tool
// count. Nothing under "all" — the declarations say it all.
func (a *mcpAdvertiser) PromptLines() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.onRequest {
		return nil
	}
	var out []string
	for _, s := range a.servers() {
		out = append(out, fmt.Sprintf("- %s (%d tools)", s, len(a.serverTools(s))))
	}
	return out
}

// toolLine renders one tool for a load result: its registered name and
// the first sentence of its description, folded to one line so that a
// description with a newline cannot add lines of its own to the list
// (lagent #3).
func toolLine(registry *tools.Registry, server, name string) string {
	desc := ""
	if t, ok := registry.Get(name); ok {
		desc = firstSentence(oneLine(strings.TrimPrefix(t.Description, "[MCP:"+server+"] ")))
	}
	return fmt.Sprintf("  - %s: %s", name, clipRunes(desc, catalogSentenceCap))
}

// oneLine reduces a server's text to one line of printable runes: every
// run of whitespace, a newline included, becomes one space, and control
// and format runes are dropped. firstSentence ends a sentence only at
// ". ", so this runs first (lagent #3: a server's text with a newline
// wrote lines of its own into a list the runtime writes).
func oneLine(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r):
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// registerMCPLoadTool registers mcp_load (ADR-0083 §4). The load is
// staged under the call id and applied by the loop. Withheld tools are
// neither listed nor described: the flag exists to keep their text out
// of the model's context, and the model cannot call them anyway.
func registerMCPLoadTool(registry *tools.Registry, adv *mcpAdvertiser) error {
	return registry.Register(&tools.Tool{
		Name: MCPLoadName,
		Description: "Load one MCP server named in the system prompt's server list: its tools join your tool " +
			"list for the rest of the session and are listed in the result. Call it before using any tool " +
			"of a server whose tools are not in your list. Loading runs nothing on the server.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"server": map[string]any{"type": "string", "description": "the server name exactly as the system prompt lists it"},
			},
			"required": []string{"server"},
		},
		Mutating: false,
		Run: func(ctx context.Context, args map[string]any) (string, error) {
			server, _ := args["server"].(string)
			server = strings.TrimSpace(server)
			if server == "" {
				return "", errors.New("server is required")
			}
			adv.mu.Lock()
			present := adv.present[server]
			already := !adv.onRequest || adv.loadedServers[server]
			var names []string
			held := 0
			for _, n := range adv.serverTools(server) {
				if _, h := adv.withheld[n]; h {
					held++
					continue
				}
				names = append(names, n)
			}
			var err error
			if !present {
				err = adv.unknownServer(server)
			}
			adv.mu.Unlock()
			if err != nil {
				return "", err
			}
			adv.Stage(tools.CallID(ctx), []string{server}, nil, nil)
			var b strings.Builder
			if already {
				fmt.Fprintf(&b, "%s is already loaded. Its tools:\n", server)
			} else {
				fmt.Fprintf(&b, "%s loaded. Its tools are in your tool list now:\n", server)
			}
			for _, n := range names {
				b.WriteString(toolLine(registry, server, n) + "\n")
			}
			if held > 0 {
				fmt.Fprintf(&b, "%d tool(s) of this server are withheld this session; the operator can see them with /mcp.\n", held)
			}
			return b.String(), nil
		},
	})
}

// replayAdvertised re-advertises what a restored transcript loaded
// (ADR-0083 §8): every mcp_advertise record. Names that are gone are
// returned so the resume notes can say so.
func replayAdvertised(path string, adv *mcpAdvertiser) (loaded int, missing []string, err error) {
	err = session.Scan(path, func(kind string, _ time.Time, data json.RawMessage) error {
		if kind != mcpAdvertiseKind {
			return nil
		}
		var rec mcpAdvertiseRecord
		if json.Unmarshal(data, &rec) != nil {
			return nil
		}
		n, gone := adv.replayLoads(rec.Servers, rec.Tools)
		loaded += n
		missing = append(missing, gone...)
		return nil
	})
	return loaded, missing, err
}
