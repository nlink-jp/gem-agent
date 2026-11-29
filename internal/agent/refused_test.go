package agent

import (
	"context"
	"testing"

	"github.com/nlink-jp/gem-agent/internal/llm"
)

// A call the runtime answers before Run is not a run of the tool: it
// leaves a remote tool's fault streak alone (lagent's release review —
// an unknown call between two identical server failures used to clear
// the streak) and keeps the attach branches shut.
func TestRefusedBeforeRunIsNotRan(t *testing.T) {
	a, _ := newAgent(t, &mockBackend{}, &approveAll{}, 5)
	tc := llm.ToolCall{ID: "b", Name: "no_such_tool", Args: map[string]any{}}
	a.mcpFaults = map[string]*mcpFault{tc.Name: {text: "server down", count: 2}}
	_, _, ran, remote := a.execCall(context.Background(), tc)
	if ran || remote != nil {
		t.Errorf("ran=%v remote=%v, want a refusal that did not run", ran, remote)
	}
	a.remoteFault(tc.Name, remote, ran, 1)
	if f := a.mcpFaults[tc.Name]; f == nil || f.count != 2 {
		t.Errorf("the refusal cleared the fault streak: %+v", f)
	}
}

// The other runtime refusals report the same way: not ran.
func TestOtherRefusalsBeforeRunAreNotRan(t *testing.T) {
	check := func(t *testing.T, a *Agent, tc llm.ToolCall) {
		t.Helper()
		a.mcpFaults = map[string]*mcpFault{tc.Name: {text: "server down", count: 2}}
		_, denied, ran, _ := a.execCall(context.Background(), tc)
		if ran || denied {
			t.Errorf("%s: ran=%v denied=%v, want a runtime refusal", tc.Name, ran, denied)
		}
		a.remoteFault(tc.Name, nil, ran, 1)
		if f := a.mcpFaults[tc.Name]; f == nil || f.count != 2 {
			t.Errorf("%s: the refusal cleared the fault streak: %+v", tc.Name, f)
		}
	}
	t.Run("not advertised", func(t *testing.T) {
		a, _ := newAgent(t, &mockBackend{}, &approveAll{}, 5)
		a.advertise = func(string) bool { return false }
		check(t, a, llm.ToolCall{ID: "a", Name: "list_files", Args: map[string]any{}})
	})
	t.Run("invalid lane", func(t *testing.T) {
		a, _ := newAgent(t, &mockBackend{}, &approveAll{}, 5)
		check(t, a, laneCall("ls", "bogus"))
	})
	t.Run("ceiling", func(t *testing.T) {
		a, _ := newAgent(t, &mockBackend{}, &denyAll{}, 5)
		a.SetReadOnly(true, "operator")
		call := llm.ToolCall{ID: "w", Name: "write_file", Args: map[string]any{"path": "x.txt", "content": "data"}}
		check(t, a, call) // the lift is asked and declined
		check(t, a, call) // declined already this turn: refused unasked
	})
	t.Run("ceiling, declined with a reason", func(t *testing.T) {
		a, _ := newAgent(t, &mockBackend{}, &denyWithReasonGate{reason: "not now"}, 5)
		a.SetReadOnly(true, "operator")
		check(t, a, llm.ToolCall{ID: "w", Name: "write_file", Args: map[string]any{"path": "x.txt", "content": "data"}})
	})
}
