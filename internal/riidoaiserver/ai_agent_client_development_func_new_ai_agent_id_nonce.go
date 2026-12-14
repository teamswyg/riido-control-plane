package riidoaiserver

import (
	"crypto/rand"
	"encoding/hex"
)

// newAIAgentIDNonce keeps a recreated agent from reusing the ID of a deleted agent on the
// same runtime. Assignment history is keyed by agent ID, so a reused ID would inherit runs.
func newAIAgentIDNonce() string {
	var raw [6]byte
	_, _ = rand.Read(raw[:])
	return hex.EncodeToString(raw[:])
}
