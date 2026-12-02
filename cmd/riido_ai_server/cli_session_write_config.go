package main

import (
	"crypto/sha256"
	"fmt"
	"github.com/teamswyg/riido-control-plane/internal/riidoaiserver"
	"os"
	"strings"
)

func runtimeCLISessionWrite(config runtimeConfig) (runtimeConfig, error) {
	const prefix = "RIIDO_AI_SERVER_CLI_SESSION_WRITE_"
	switch os.Getenv(prefix + "ENABLED") {
	case "", "false":
		return config, nil
	case "true":
	default:
		return runtimeConfig{}, fmt.Errorf("invalid session write enable setting")
	}
	if os.Getenv("RIIDO_AI_SERVER_CLI_NATIVE_SESSION_FENCE") != "true" {
		return runtimeConfig{}, fmt.Errorf("session writes require the shared native session fence")
	}
	credential := os.Getenv(prefix + "SERVICE_TOKEN")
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
	if jobToken := os.Getenv("RIIDO_AI_SERVER_CLI_JOB_READ_SERVICE_TOKEN"); jobToken != "" {
		if len(jobToken) < 32 || len(jobToken) > 512 || strings.IndexFunc(jobToken, func(r rune) bool { return r < 33 || r > 126 }) >= 0 || jobToken == credential || jobToken == os.Getenv(envExternalAuthzAPIKey) || jobToken == os.Getenv(envCLIThreadReadServiceToken) || jobToken == os.Getenv(envCLIAgentReadServiceToken) {
			return runtimeConfig{}, fmt.Errorf("job status requires a dedicated service credential")
		}
		jobDigest := fmt.Sprintf("%x", sha256.Sum256([]byte(jobToken)))
		for _, item := range creds {
			if jobToken == strings.TrimSpace(item.Token) || strings.EqualFold(jobDigest, strings.TrimSpace(item.TokenSHA256)) {
				return runtimeConfig{}, fmt.Errorf("job status requires a dedicated service credential")
			}
		}
		config.CLIJobReadTokenHash = sha256.Sum256([]byte(jobToken))
	}
	config.SessionWriteAuthorizer, err = riidoaiserver.NewSessionWriteAuthorizer(os.Getenv(prefix+"MONOLITH_ORIGIN"), os.Getenv(prefix+"RESOURCE"), credential)
	return config, err
}
