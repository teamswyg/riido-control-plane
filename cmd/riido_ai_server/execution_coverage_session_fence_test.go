package main

import (
	"strings"
	"testing"

	"github.com/teamswyg/riido-control-plane/internal/riidoaiserver"
)

func TestExecutionCoverageRuntimeStartsSessionWorkerWithNativeFence(t *testing.T) {
	clearRiidoAIServerEnv(t)
	t.Setenv(envExecutionCoverageEnrollment, "true")
	t.Setenv(envAIAgentClientDev, "true")
	t.Setenv(envAIAgentClientTable, "test-assignments")
	t.Setenv(envAWSRegion, "ap-northeast-2")
	t.Setenv(envAWSContainerCredentialsFullURI, "http://127.0.0.1:1/credentials")
	t.Setenv(envCLINativeSessionFence, "true")
	t.Setenv("RIIDO_AI_SERVER_CLI_SESSION_WRITE_ENABLED", "true")
	t.Setenv("RIIDO_AI_SERVER_CLI_SESSION_WRITE_MONOLITH_ORIGIN", "https://monolith.example.test")
	t.Setenv("RIIDO_AI_SERVER_CLI_SESSION_WRITE_RESOURCE", "https://control-plane.example.test")
	t.Setenv("RIIDO_AI_SERVER_CLI_SESSION_WRITE_SERVICE_TOKEN", strings.Repeat("s", 32))

	config, err := configFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	defer closeRuntimeConfig(config)
	if config.SessionWriteAuthorizer == nil || !config.ExecutionCoverageEnrollment {
		t.Fatal("session write authorization and execution coverage must both be active")
	}
	store := riidoaiserver.NewStoreWithConfig(riidoaiserver.StoreConfig{OperationStore: config.AssignmentOperationStore})
	defer store.Close()
	stop, err := riidoaiserver.StartExternalSessionJobs(store, &riidoaiserver.PersistentAIAgentClientStore{}, config.SessionWriteAuthorizer)
	if err != nil {
		t.Fatal(err)
	}
	stop()
}
