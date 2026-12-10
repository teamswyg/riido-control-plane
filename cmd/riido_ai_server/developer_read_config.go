package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"

	"github.com/teamswyg/riido-control-plane/internal/riidoaiserver"
)

const envDeveloperReadConfig = "RIIDO_AI_SERVER_DEVELOPER_READ_CONFIG_JSON"

func developerReadsFromEnv() (*riidoaiserver.DeveloperReadVerifier, error) {
	raw := os.Getenv(envDeveloperReadConfig)
	if raw == "" {
		return nil, nil
	}
	invalid := func() (*riidoaiserver.DeveloperReadVerifier, error) {
		return nil, errors.New("invalid developer read configuration")
	}
	if len(raw) > 4096 {
		return invalid()
	}
	var config struct {
		Issuer   string `json:"issuer"`
		Resource string `json:"resource"`
		Key      string `json:"signing_key"`
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&config) != nil || decoder.Decode(new(any)) != io.EOF {
		return invalid()
	}
	for _, name := range []string{envExternalAuthzAPIKey, envCLIThreadReadServiceToken, envCLIAgentReadServiceToken, "RIIDO_AI_SERVER_COMMENT_DELIVERY_KEY", "RIIDO_AI_SERVER_AGENT_SOURCE_STATE_KEY"} {
		if config.Key == os.Getenv(name) {
			return invalid()
		}
	}
	credentials, err := parseAuthzTokenCredentialsJSON(os.Getenv(envAuthzTokensJSON))
	if err != nil {
		return invalid()
	}
	provision, err := reviewAccountProvisioningFromEnv()
	if err != nil {
		return invalid()
	}
	if provision != nil {
		credentials = append(credentials, provision.Credential)
	}
	digest := sha256.Sum256([]byte(config.Key))
	for _, credential := range credentials {
		if config.Key == strings.TrimSpace(credential.Token) || strings.EqualFold(hex.EncodeToString(digest[:]), strings.TrimSpace(credential.TokenSHA256)) {
			return invalid()
		}
	}
	return riidoaiserver.NewDeveloperReadVerifier(config.Issuer, config.Resource, config.Key)
}

func runtimeDeveloperReads(config runtimeConfig) (runtimeConfig, error) {
	var err error
	config.DeveloperReads, err = developerReadsFromEnv()
	if err != nil {
		return runtimeConfig{}, err
	}
	return runtimeCLIThreadRead(config)
}
