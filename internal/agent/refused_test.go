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
