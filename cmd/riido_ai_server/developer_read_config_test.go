package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDeveloperReadConfigIsDefaultOffAndUsesDedicatedCredential(t *testing.T) {
	t.Setenv(envDeveloperReadConfig, "")
	if verifier, err := developerReadsFromEnv(); verifier != nil || err != nil {
		t.Fatal("reader must default off")
	}
	key := strings.Repeat("r", 32)
	raw, _ := json.Marshal(map[string]string{"issuer": "https://monolith.example.test", "resource": "https://cp.example.test", "signing_key": key})
	t.Setenv(envDeveloperReadConfig, string(raw))
	if verifier, err := developerReadsFromEnv(); verifier == nil || err != nil {
		t.Fatal("valid reader not configured", err)
	}
	for _, name := range []string{envExternalAuthzAPIKey, envCLIThreadReadServiceToken, envCLIAgentReadServiceToken} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, key)
			if _, err := developerReadsFromEnv(); err == nil || strings.Contains(err.Error(), key) {
				t.Fatal("shared credential accepted or exposed")
			}
		})
	}
	t.Setenv(envDeveloperReadConfig, string(raw)+`{}`)
	if _, err := developerReadsFromEnv(); err == nil {
		t.Fatal("multiple JSON values accepted")
	}
}
