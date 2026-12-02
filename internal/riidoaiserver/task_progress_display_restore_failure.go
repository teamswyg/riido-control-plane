package riidoaiserver

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

// Keep replay events on the original decoder and re-run it for record failures
// to retain validation priority and error details. The same payload is decoded;
// this never substitutes cached state.
func decodeSavedProgressDisplayOriginal(raw []byte, target any, lines *[]AgentThreadProgressLine) error {
	if err := json.Unmarshal(raw, target); err != nil {
		return err
	}
	var saved struct {
		Lines []struct {
			DisplayMessage string `json:"display_message"`
		} `json:"lines"`
	}
	if err := json.Unmarshal(raw, &saved); err != nil {
		return err
	}
	for i, line := range saved.Lines {
		text := strings.TrimSpace(line.DisplayMessage)
		if i < len(*lines) && !strings.ContainsAny(text, "\r\n") && utf8.RuneCountInString(text) <= 180 {
			(*lines)[i].displayMessage = text
		}
	}
	return nil
}
