package riidoaiserver

import (
	"strings"

	providercatalog "github.com/teamswyg/riido-contracts/provider/catalog"
)

func normalizeRuntimeKind(kind RuntimeKind) RuntimeKind {
	kind = RuntimeKind(strings.TrimSpace(string(kind)))
	if kind == "claude" {
		return RuntimeKindClaudeCode
	}
	switch kind {
	case RuntimeKindCodex, RuntimeKindClaudeCode, RuntimeKindCursor, RuntimeKindOpenClaw, RuntimeKindGemini, RuntimeKindCopilot, RuntimeKindAntigravity, RuntimeKindMuse, RuntimeKindGoogleGemini:
		return kind
	}
	return ""
}

func normalizeRuntimeModels(kind RuntimeKind, models []RuntimeModelRecord) []RuntimeModelRecord {
	out := make([]RuntimeModelRecord, 0, len(models))
	seen := map[string]struct{}{}
	for _, model := range models {
		model.ModelID = strings.TrimSpace(model.ModelID)
		model.Label = strings.TrimSpace(model.Label)
		if model.ModelID == "" {
			continue
		}
		if _, ok := seen[model.ModelID]; ok {
			continue
		}
		seen[model.ModelID] = struct{}{}
		if model.Label == "" {
			model.Label = model.ModelID
		}
		out = append(out, model)
	}
	if len(out) == 0 {
		return []RuntimeModelRecord{defaultRuntimeModel(kind)}
	}
	return out
}

func defaultRuntimeModel(kind RuntimeKind) RuntimeModelRecord {
	switch kind {
	case RuntimeKindGoogleGemini:
		return RuntimeModelRecord{ModelID: providercatalog.DefaultRuntimeModelID, Label: "Gemini", IsDefault: true}
	case RuntimeKindMuse:
		return RuntimeModelRecord{ModelID: providercatalog.DefaultRuntimeModelID, Label: "Muse Code", IsDefault: true}
	case RuntimeKindAntigravity:
		return RuntimeModelRecord{ModelID: providercatalog.DefaultRuntimeModelID, Label: "Antigravity default", IsDefault: true}
	case RuntimeKindGemini:
		return RuntimeModelRecord{ModelID: providercatalog.DefaultGeminiModelID, Label: "Gemini CLI default", IsDefault: true}
	case RuntimeKindCopilot:
		return RuntimeModelRecord{ModelID: providercatalog.DefaultRuntimeModelID, Label: "GitHub Copilot default", IsDefault: true}
	case RuntimeKindCodex:
		return RuntimeModelRecord{ModelID: providercatalog.DefaultCodexModelID, Label: "Codex 기본 모델", IsDefault: true}
	case RuntimeKindClaudeCode:
		return RuntimeModelRecord{ModelID: providercatalog.DefaultClaudeModelID, Label: "Claude Code 기본 모델", IsDefault: true}
	case RuntimeKindCursor:
		return RuntimeModelRecord{ModelID: providercatalog.DefaultCursorModelID, Label: "Cursor Auto", IsDefault: true}
	case RuntimeKindOpenClaw:
		return RuntimeModelRecord{ModelID: providercatalog.DefaultOpenClawModelID, Label: "OpenClaw 기본 모델", IsDefault: true}
	default:
		return RuntimeModelRecord{ModelID: providercatalog.DefaultRuntimeModelID, Label: "기본 모델", IsDefault: true}
	}
}

func runtimeProviderForAIAgentRuntime(kind RuntimeKind) string {
	kind = normalizeRuntimeKind(kind)
	if kind == RuntimeKindClaudeCode {
		return "claude"
	}
	return string(kind)
}
