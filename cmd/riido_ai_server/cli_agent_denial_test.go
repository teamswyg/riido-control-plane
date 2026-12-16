package main

import "testing"

func TestCLIAgentDenialReporter(t *testing.T) {
	for _, profile := range []string{"", "development", "production", "unknown"} {
		if cliAgentDenialReporter(profile) != nil {
			t.Fatalf("unexpected reporter for %q", profile)
		}
	}
	t.Setenv(envAIAgentDaemonProfile, "testnet")
	profile, err := daemonProfileFromEnv()
	if err != nil || cliAgentDenialReporter(profile) == nil {
		t.Fatal("missing testnet reporter")
	}
}
