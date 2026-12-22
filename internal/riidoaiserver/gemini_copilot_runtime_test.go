package riidoaiserver

import "testing"

func TestGeminiCopilotRuntimeProjection(t *testing.T) {
	for _, k := range []RuntimeKind{RuntimeKindGemini, RuntimeKindCopilot, RuntimeKindAntigravity, "gemini_google", "muse"} {
		if normalizeRuntimeKind(k) != k || runtimeProviderForAIAgentRuntime(k) != string(k) {
			t.Fatalf("runtime lost: %s", k)
		}
		m := defaultRuntimeModel(k)
		if m.ModelID == "" || !m.IsDefault {
			t.Fatal(m)
		}
	}
}
