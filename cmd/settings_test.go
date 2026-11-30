package cmd

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nlink-jp/gem-agent/internal/agent"
	"github.com/nlink-jp/gem-agent/internal/config"
	"github.com/nlink-jp/gem-agent/internal/policy"
	"github.com/nlink-jp/gem-agent/internal/termimg"
	"github.com/nlink-jp/gem-agent/internal/tools"
	"github.com/nlink-jp/gem-agent/internal/tui"
)

func newStore(t *testing.T) *settingsStore {
	t.Helper()
	projectDir := t.TempDir()
	reg, err := tools.New(projectDir,
		func(ctx context.Context, command string) *exec.Cmd {
			return exec.CommandContext(ctx, "/bin/bash", "-c", command)
		}, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{}
	cfg.Approval.Tools = map[string]string{}
	ag := agent.New(agent.Options{Registry: reg, MaxTurns: 1})
	s := &settingsStore{
		cfg: cfg, projectCfg: &config.ProjectConfig{},
		policyFile: &config.PolicyFile{Tools: map[string]string{}, Projects: map[string]config.ProjectPolicy{}},
		policyPath: filepath.Join(t.TempDir(), config.PolicyFileName),
		projectDir: projectDir, registry: reg, ag: ag,
	}
	if _, err := s.Rebuild(); err != nil {
		t.Fatal(err)
	}
	return s
}

func rowFor(d tui.SettingsData, label string) (tui.SettingRow, bool) {
	for _, r := range d.Rows {
		if r.Label == label {
			return r, true
		}
	}
	return tui.SettingRow{}, false
}

// The panel exists because four precedence layers were invisible.
func TestSettingsRowsCarryProvenance(t *testing.T) {
	s := newStore(t)
	s.cfg.Sources = map[string]string{"model.name": config.FromFlag}
	d := s.data()

	row, ok := rowFor(d, "model.name")
	if !ok || row.Source != config.FromFlag {
		t.Errorf("model.name row = %+v", row)
	}
	if len(row.Values) != 0 {
		t.Error("model.name must be read-only: changing it needs a new backend client")
	}
	if row.Detail == "" {
		t.Error("a read-only row must say why, or pressing Enter looks broken")
	}
	if sandbox, _ := rowFor(d, "sandbox.enabled"); len(sandbox.Values) != 0 {
		t.Error("the sandbox switch must not be a menu item")
	}
	// Review round 2: the theme row was editable but applied NOTHING
	// (styles are built once at startup) — read-only with a restart
	// note is the honest shape, like tui.language.
	if theme, _ := rowFor(d, "tui.theme"); len(theme.Values) != 0 {
		t.Error("tui.theme must be read-only — the panel cannot restyle a running session")
	} else if theme.Detail == "" {
		t.Error("the read-only theme row must say when it applies")
	}
}

// Editing a policy writes the machine-owned file and takes effect at
// once — the panel and the running agent must not disagree.
func TestSettingsPolicyEditPersistsAndApplies(t *testing.T) {
	s := newStore(t)
	d, line := s.Apply(tui.SettingChange{Tool: "write_file", Value: "never", Scope: tui.ScopeGlobal})
	if !strings.Contains(line, "never") || !strings.Contains(line, config.PolicyFileName) {
		t.Errorf("line = %q, want it to name the value and the file", line)
	}
	if row, _ := rowFor(d, "write_file"); row.Value != "never" || row.Source != config.PolicyFileName {
		t.Errorf("row = %+v", row)
	}

	back, err := config.LoadPolicyFile(s.policyPath)
	if err != nil {
		t.Fatal(err)
	}
	if back.Tools["write_file"] != "never" {
		t.Errorf("policy file = %+v", back)
	}
	if s.current.For("write_file") != policy.NeverAsk {
		t.Error("the edit did not reach the resolved policy")
	}
}

// Project scope is expressed inside the machine-owned file, so nothing
// is written into the operator's repository (ADR-0009 §4).
func TestSettingsProjectScopeStaysOutOfTheRepository(t *testing.T) {
	s := newStore(t)
	if _, line := s.Apply(tui.SettingChange{Tool: "edit_file", Value: "never", Scope: tui.ScopeProject}); !strings.Contains(line, "in ") {
		t.Errorf("line = %q, want it to name the project scope", line)
	}
	back, err := config.LoadPolicyFile(s.policyPath)
	if err != nil {
		t.Fatal(err)
	}
	if back.Projects[s.projectDir].Tools["edit_file"] != "never" {
		t.Errorf("project policy = %+v", back.Projects)
	}
	if len(back.Tools) != 0 {
		t.Errorf("a project-scoped edit leaked into the global table: %v", back.Tools)
	}
	// And nothing was written into the project itself.
	if _, err := config.LoadProject(s.projectDir); err != nil {
		t.Fatal(err)
	}
	if pc, _ := config.LoadProject(s.projectDir); len(pc.Approval.Tools) != 0 {
		t.Errorf("the settings panel wrote into the repository: %v", pc.Approval.Tools)
	}
}

// "default" removes the entry rather than recording a third state.
func TestSettingsDefaultRemovesTheEntry(t *testing.T) {
	s := newStore(t)
	s.Apply(tui.SettingChange{Tool: "write_file", Value: "never", Scope: tui.ScopeGlobal})
	d, line := s.Apply(tui.SettingChange{Tool: "write_file", Value: "default", Scope: tui.ScopeGlobal})
	if !strings.Contains(line, "default") {
		t.Errorf("line = %q", line)
	}
	back, _ := config.LoadPolicyFile(s.policyPath)
	if len(back.Tools) != 0 {
		t.Errorf("the entry survived: %v", back.Tools)
	}
	if row, _ := rowFor(d, "write_file"); row.Value != "default" {
		t.Errorf("row = %+v", row)
	}
}

// A hand-written entry that the UI overrode must be visible as such,
// not mysterious.
func TestSettingsShowsWhichFileDecided(t *testing.T) {
	s := newStore(t)
	s.cfg.Approval.Tools["shell_exec"] = "always"
	if _, err := s.Rebuild(); err != nil {
		t.Fatal(err)
	}
	if row, _ := rowFor(s.data(), "shell_exec"); row.Source != config.FromFile || row.Value != "always" {
		t.Errorf("row = %+v, want it attributed to config.toml", row)
	}
	s.Apply(tui.SettingChange{Tool: "shell_exec", Value: "never", Scope: tui.ScopeGlobal})
	row, _ := rowFor(s.data(), "shell_exec")
	if row.Value != "never" || row.Source != config.PolicyFileName {
		t.Errorf("row = %+v, want the UI edit to win and say so", row)
	}
}

func TestSettingsSessionTogglesTakeEffectImmediately(t *testing.T) {
	s := newStore(t)
	if s.ag.AutoApprove() {
		t.Fatal("precondition")
	}
	if _, line := s.Apply(tui.SettingChange{Label: "agent.auto_approve", Value: "true"}); !strings.Contains(line, "this session") {
		t.Errorf("line = %q, want it to say the change is not persisted", line)
	}
	if !s.ag.AutoApprove() {
		t.Error("the toggle did not reach the agent")
	}
	s.Apply(tui.SettingChange{Label: "agent.auto_compact", Value: "true"})
	if !s.ag.AutoCompact() {
		t.Error("auto-compact toggle did not reach the agent")
	}
}

func TestWriteSettingsTableGroupsBySection(t *testing.T) {
	s := newStore(t)
	var b strings.Builder
	writeSettingsTable(&b, s.data())
	out := b.String()
	for _, want := range []string{"[backend]", "[approval policy]", "model.name", "write_file", "editable in the TUI"} {
		if !strings.Contains(out, want) {
			t.Errorf("table is missing %q:\n%s", want, out)
		}
	}
}

// An untrusted project's "never" is dropped (ADR-0008). Crediting it as
// the deciding source would tell the operator the opposite of the truth.
func TestSettingsMarksAnIgnoredProjectEntry(t *testing.T) {
	s := newStore(t)
	s.projectCfg.Approval.Tools = map[string]string{"read_file": "never"}
	if _, err := s.Rebuild(); err != nil {
		t.Fatal(err)
	}
	row, _ := rowFor(s.data(), "read_file")
	if row.Value != "default" {
		t.Fatalf("an untrusted project loosened a gate: %+v", row)
	}
	if !strings.Contains(row.Source, "ignored") {
		t.Errorf("source = %q, want it to say the entry was ignored", row.Source)
	}

	// Trusted, the same entry decides — and is credited.
	s.cfg.Approval.TrustedProjects = []string{s.projectDir}
	s.mayLoosen = true
	if _, err := s.Rebuild(); err != nil {
		t.Fatal(err)
	}
	row, _ = rowFor(s.data(), "read_file")
	if row.Value != "never" || row.Source != config.ProjectFileName {
		t.Errorf("trusted row = %+v", row)
	}
}

// The ceiling and its watcher are rows the panel can move, and the ADR
// promised their provenance would be visible there. Nothing covered
// either half (independent review, pass 2).
func TestSettingsCeilingRowsMoveAndReportSession(t *testing.T) {
	s := newStore(t)
	s.cfg.Sources = map[string]string{
		"agent.read_only": config.FromFile, "agent.read_only_auto": config.FromFile,
	}
	d := s.data() // the startup build: the baseline for "has it moved?"

	for _, label := range []string{"agent.read_only", "agent.read_only_auto"} {
		row, ok := rowFor(d, label)
		if !ok {
			t.Fatalf("%s has no row", label)
		}
		if row.Value != "false" || row.Source != config.FromFile {
			t.Errorf("%s at startup = %+v", label, row)
		}
	}

	d, line := s.Apply(tui.SettingChange{Label: "agent.read_only", Value: "true"})
	if !s.ag.CeilingState().ReadOnly {
		t.Error("the row did not reach the agent")
	}
	if !strings.Contains(line, "read-only: true") {
		t.Errorf("scrollback line = %q", line)
	}
	row, _ := rowFor(d, "agent.read_only")
	if row.Value != "true" || row.Source != "session" {
		t.Errorf("after the edit = %+v, want true/session", row)
	}
	// The watcher is the other setting and must not have moved with it.
	if row, _ := rowFor(d, "agent.read_only_auto"); row.Value != "false" || row.Source != config.FromFile {
		t.Errorf("the watcher moved with the ceiling: %+v", row)
	}

	d, _ = s.Apply(tui.SettingChange{Label: "agent.read_only_auto", Value: "true"})
	if !s.ag.CeilingState().Auto {
		t.Error("the watcher row did not reach the agent")
	}
	if row, _ := rowFor(d, "agent.read_only_auto"); row.Value != "true" || row.Source != "session" {
		t.Errorf("watcher after the edit = %+v", row)
	}
}

// Provenance follows the value, not the panel. /readonly, shift+tab, the
// lift dialog and the watcher all move these settings without the panel
// hearing about it, and the row then showed a live value credited to the
// config file that says the opposite (independent review, pass 2).
func TestSettingsLiveRowsCreditTheSessionForChangesMadeElsewhere(t *testing.T) {
	s := newStore(t)
	s.cfg.Sources = map[string]string{
		"agent.read_only": config.FromFile, "agent.auto_approve": config.FromFile,
	}
	s.data() // startup baseline

	// Moved behind the panel's back, the way every other surface does it.
	s.ag.SetReadOnly(true, "auto")
	s.ag.SetAutoApprove(true)

	d := s.data()
	for _, label := range []string{"agent.read_only", "agent.auto_approve"} {
		row, _ := rowFor(d, label)
		if row.Value != "true" {
			t.Errorf("%s row does not show the live value: %+v", label, row)
		}
		if row.Source != "session" {
			t.Errorf("%s credits %q for a value this session set", label, row.Source)
		}
	}

	// And back again: a value returned to where it started is the
	// startup layer's again, not the session's.
	s.ag.SetReadOnly(false, "operator")
	if row, _ := rowFor(s.data(), "agent.read_only"); row.Source != config.FromFile {
		t.Errorf("restored value still credited to the session: %+v", row)
	}
}

// The runtime switches automatic compaction off after repeated failures
// (#7): the row shows false and credits the session, not the
// configuration that says true. /clear restores it, and the row is the
// file's again.
func TestSettingsAutoCompactCreditsARuntimeSwitchOff(t *testing.T) {
	s := newStore(t)
	s.cfg.Sources = map[string]string{"agent.auto_compact": config.FromFile}
	s.ag.SetAutoCompact(true)
	s.startValues = nil // the startup build, with the configured true
	s.data()

	s.ag.SetAutoCompact(false) // not through the panel: no session edit
	row, _ := rowFor(s.data(), "agent.auto_compact")
	if row.Value != "false" || row.Source != "session" {
		t.Errorf("a switch-off outside the panel reads %+v, want false/session", row)
	}
	s.ag.SetAutoCompact(true)
	if row, _ := rowFor(s.data(), "agent.auto_compact"); row.Value != "true" || row.Source != config.FromFile {
		t.Errorf("back where it started reads %+v, want true from the file", row)
	}
}

// One rule per row: a setting returned to its startup value reads as the
// startup layer's again, whichever surface moved it. The panel's own
// edit history must not outvote the value, or the same net change reads
// differently depending on where the operator typed it (second
// independent review).
func TestSettingsProvenanceAgreesAcrossSurfaces(t *testing.T) {
	viaPanel := newStore(t)
	viaPanel.cfg.Sources = map[string]string{"agent.read_only": config.FromFile}
	viaPanel.data()
	viaPanel.Apply(tui.SettingChange{Label: "agent.read_only", Value: "true"})
	d, _ := viaPanel.Apply(tui.SettingChange{Label: "agent.read_only", Value: "false"})
	panelRow, _ := rowFor(d, "agent.read_only")

	viaSlash := newStore(t)
	viaSlash.cfg.Sources = map[string]string{"agent.read_only": config.FromFile}
	viaSlash.data()
	viaSlash.ag.SetReadOnly(true, "operator")
	viaSlash.ag.SetReadOnly(false, "operator")
	slashRow, _ := rowFor(viaSlash.data(), "agent.read_only")

	if panelRow.Value != slashRow.Value || panelRow.Source != slashRow.Source {
		t.Errorf("same net change reads differently: panel %+v vs /readonly %+v", panelRow, slashRow)
	}
	if panelRow.Source != config.FromFile {
		t.Errorf("a value back at its startup value is still credited to the session: %+v", panelRow)
	}
}

// TestSettingsAnswersWhatTheImageProbeFound: every refusal to draw is
// silent by design (ADR-0090), and the probe runs once before the UI exists
// and cannot be re-run mid-session — so "auto" is the one setting whose
// effect the operator cannot derive from the file or from the screen. The
// panel is where that question is asked, and it answers with the protocol
// the probe actually resolved, the way tui.language answers with the
// language it resolved.
func TestSettingsAnswersWhatTheImageProbeFound(t *testing.T) {
	for _, tc := range []struct {
		configured string
		resolved   termimg.Protocol
		want       string
	}{
		{"auto", termimg.ITerm2, "auto (→ iterm2)"},
		{"auto", termimg.Kitty, "auto (→ kitty)"},
		{"auto", termimg.None, "auto (→ none)"},
		{"off", termimg.None, "off"},
		{"iterm", termimg.ITerm2, "iterm"},
	} {
		s := newStore(t)
		s.cfg.TUI.Images = tc.configured
		s.images = tc.resolved
		row, ok := rowFor(s.data(), "tui.images")
		if !ok {
			t.Fatal("the panel does not list tui.images at all")
		}
		if row.Value != tc.want {
			t.Errorf("configured %q resolving to %v: row shows %q, want %q",
				tc.configured, tc.resolved, row.Value, tc.want)
		}
	}
}

// The notice setting is on the panel with its value (ADR-0104): it is
// read at start, so the row is read-only and says what is in force.
func TestSettingsPanelShowsNotify(t *testing.T) {
	for _, v := range []string{"bell", "osc9", "off"} {
		s := newStore(t)
		s.cfg.TUI.Notify = v
		row, ok := rowFor(s.data(), "tui.notify")
		if !ok {
			t.Fatal("the panel does not list tui.notify at all")
		}
		if row.Value != v {
			t.Errorf("configured %q: row shows %q", v, row.Value)
		}
	}
}

// ADR-0074 §1: a project file changed since it was pinned may tighten,
// never loosen, and a settings edit in the same session does not change
// that. Being listed in trusted_projects is only half of the condition.
func TestRebuildKeepsTheStartupDecisionOnLoosening(t *testing.T) {
	for _, tc := range []struct {
		name      string
		mayLoosen bool
		wantNever bool
	}{
		{"declined at startup", false, false},
		{"allowed at startup", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newStore(t)
			s.cfg.Approval.TrustedProjects = []string{s.projectDir}
			s.projectCfg.Approval.Tools = map[string]string{"shell_exec": "never"}
			s.mayLoosen = tc.mayLoosen
			if _, err := s.Rebuild(); err != nil {
				t.Fatal(err)
			}
			row, _ := rowFor(s.data(), "shell_exec")
			if (row.Value == "never") != tc.wantNever {
				t.Errorf("row = %+v, want never = %v", row, tc.wantNever)
			}
		})
	}
}
