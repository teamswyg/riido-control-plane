package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"

	"github.com/teamswyg/riido-control-plane/internal/riidoaiserver"
)

const envCLINativeSessionFence = "RIIDO_AI_SERVER_CLI_NATIVE_SESSION_FENCE"

func runtimeCLISessionWrite(config runtimeConfig) (runtimeConfig, error) {
	switch os.Getenv("RIIDO_AI_SERVER_CLI_SESSION_WRITE_ENABLED") {
	case "", "false":
		return config, nil
	case "true":
	default:
		return runtimeConfig{}, fmt.Errorf("invalid session write enable setting")
	}
	if os.Getenv(envCLINativeSessionFence) != "true" {
		return runtimeConfig{}, fmt.Errorf("session writes require the shared native session fence")
	}
	credential := os.Getenv("RIIDO_AI_SERVER_CLI_SESSION_WRITE_SERVICE_TOKEN")
	for _, name := range []string{envExternalAuthzAPIKey, envCLIThreadReadServiceToken, envCLIAgentReadServiceToken} {
		if credential == os.Getenv(name) {
			return runtimeConfig{}, fmt.Errorf("session write requires a dedicated service credential")
		}
	}
	creds, err := parseAuthzTokenCredentialsJSON(os.Getenv(envAuthzTokensJSON))
	if err != nil {
		return runtimeConfig{}, err
	}
	review, err := reviewAccountProvisioningFromEnv()
	if err != nil {
		return runtimeConfig{}, err
	}
	if review != nil {
		creds = append(creds, review.Credential)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(credential)))
	for _, item := range creds {
		if credential == strings.TrimSpace(item.Token) || strings.EqualFold(digest, strings.TrimSpace(item.TokenSHA256)) {
			return runtimeConfig{}, fmt.Errorf("session write requires a dedicated service credential")
		}
	}
	jobToken := os.Getenv("RIIDO_AI_SERVER_CLI_JOB_READ_SERVICE_TOKEN")
	runToken := os.Getenv("RIIDO_AI_SERVER_CLI_RUN_READ_SERVICE_TOKEN")
	if runToken != "" && runToken == jobToken {
		return runtimeConfig{}, fmt.Errorf("job and run status credentials must differ")
	}
	for _, entry := range []struct {
		token  string
		target *[32]byte
	}{{jobToken, &config.CLIJobReadTokenHash}, {runToken, &config.CLIRunReadTokenHash}} {
		if entry.token == "" {
			continue
		}
		if len(entry.token) < 32 || len(entry.token) > 512 || strings.IndexFunc(entry.token, func(r rune) bool { return r < 33 || r > 126 }) >= 0 || entry.token == credential || entry.token == os.Getenv(envExternalAuthzAPIKey) || entry.token == os.Getenv(envCLIThreadReadServiceToken) || entry.token == os.Getenv(envCLIAgentReadServiceToken) {
			return runtimeConfig{}, fmt.Errorf("CLI record reads require a dedicated service credential")
		}
		jobDigest := fmt.Sprintf("%x", sha256.Sum256([]byte(entry.token)))
		for _, item := range creds {
			if entry.token == strings.TrimSpace(item.Token) || strings.EqualFold(jobDigest, strings.TrimSpace(item.TokenSHA256)) {
				return runtimeConfig{}, fmt.Errorf("CLI record reads require a dedicated service credential")
			}
		}
		*entry.target = sha256.Sum256([]byte(entry.token))
	}
	config.SessionWriteAuthorizer, err = riidoaiserver.NewSessionWriteAuthorizer(os.Getenv("RIIDO_AI_SERVER_CLI_SESSION_WRITE_MONOLITH_ORIGIN"), os.Getenv("RIIDO_AI_SERVER_CLI_SESSION_WRITE_RESOURCE"), credential)
	return config, err
}
