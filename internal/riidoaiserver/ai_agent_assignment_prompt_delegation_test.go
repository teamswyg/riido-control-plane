package riidoaiserver

import (
	"strings"
	"testing"
)

// RIID-9333: the runtimes already ship native sub-agents (Claude Code tasks,
// Codex multi-agent). The prompt lets the Agent use them for independent parts
// inside the same run and report once, instead of reading the same-response rule
// as a ban on splitting work.
func TestAssignmentPromptAllowsNativeSubAgentsWithinTheRun(t *testing.T) {
	t.Parallel()
	prompt, err := ComposeAIAgentAssignmentPrompt(AIAgentAssignmentPromptInput{
		TaskID:  "task-split",
		Context: AIAgentTaskContext{Component: AIAgentTaskContextComponent{ID: "task-split", ComponentType: "task", Title: "세 화면 QA 정리"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"independent parts",
		"built-in sub-agents",
		"within this same run",
		"combine their results and report the outcome once in this thread",
	} {
		if !strings.Contains(prompt.Prompt, want) {
			t.Fatalf("prompt missing %q", want)
		}
	}
}
