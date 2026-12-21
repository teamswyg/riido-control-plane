package riidoaiserver

import "testing"

func TestMessageReactionEmojiPresentationFormIsLocal(t *testing.T) {
	for input, want := range map[string]string{
		"2764":        "2764-fe0f",
		"2764-fe0f":   "2764-fe0f",
		"00a9":        "00a9-fe0f",
		"1f441":       "1f441-fe0f",
		"1f440":       "1f440",
		"2705":        "2705",
		"274c":        "274c",
		"1f44d-1f3fb": "1f44d-1f3fb",
	} {
		got, err := normalizeMessageReactionEmoji(input)
		if err != nil || got != want {
			t.Fatalf("%q: got %q err=%v, want %q", input, got, err, want)
		}
	}
}
