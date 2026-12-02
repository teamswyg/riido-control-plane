package riidoaiserver

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

// This decoder belongs only to server-owned thread records. Replay events keep
// their original decoder; ingress still ignores saved display text.
type restoredTaskProgressFields AgentThreadProgressLine

type restoredTaskProgressLine struct {
	restoredTaskProgressFields
	DisplayMessage string `json:"display_message"`
}

type restoredTaskProgressLines struct {
	present bool
	rows    []restoredTaskProgressLine
}

func (lines *restoredTaskProgressLines) UnmarshalJSON(raw []byte) error {
	lines.present = true
	// Ingress resets public fields on every row, including null and reused rows.
	// The saved-display pass instead retains omitted display fields by position,
	// even when a duplicate array shrinks then expands into its old backing.
	backing := lines.rows[:cap(lines.rows)]
	for i := range backing {
		backing[i].restoredTaskProgressFields = restoredTaskProgressFields{}
	}
	return json.Unmarshal(raw, &lines.rows)
}

func (lines restoredTaskProgressLines) values() []AgentThreadProgressLine {
	if lines.rows == nil {
		return nil
	}
	values := make([]AgentThreadProgressLine, len(lines.rows))
	for i, line := range lines.rows {
		values[i] = AgentThreadProgressLine(line.restoredTaskProgressFields)
		text := strings.TrimSpace(line.DisplayMessage)
		if !strings.ContainsAny(text, "\r\n") && utf8.RuneCountInString(text) <= 180 {
			values[i].displayMessage = text
		}
	}
	return values
}
