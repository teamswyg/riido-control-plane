package main

import "testing"

func TestRejectProductionCLIInstallationAudienceMismatch(t *testing.T) {
	c := fixture()
	for i := range c.Environment {
		if c.Environment[i].Name == "RIIDO_AI_SERVER_CLI_INSTALLATION_RESOURCE" {
			c.Environment[i].Value = "https://ai-api.riido.io"
		}
	}
	if err := validateFixture(c); err == nil {
		t.Fatal("accepted the AI server as the CLI installation resource")
	}
}
