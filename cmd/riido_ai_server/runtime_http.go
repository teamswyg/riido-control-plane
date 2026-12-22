package main

import (
	"log/slog"
	"net/http"
	"time"

	controlplaneowner "github.com/teamswyg/riido-control-plane/internal/ownergraphql/controlplane"
	"github.com/teamswyg/riido-control-plane/internal/riidoaiserver"
)

func newRuntimeHTTPServers(config runtimeConfig, store *riidoaiserver.Store, aiAgentClient riidoaiserver.AIAgentClientStore, httpTransactions *riidoaiserver.HTTPTransactionMetrics, traceRecorder riidoaiserver.TraceRecorder) []*http.Server {
	return runtimeHTTPServers(config, newRuntimeHandler(config, store, aiAgentClient, httpTransactions, traceRecorder))
}

func runtimeHTTPServers(config runtimeConfig, handler http.Handler) []*http.Server {
	servers := []*http.Server{
		{
			Addr:              config.Addr,
			Handler:           observeRuntimeReadyProbe(handler),
			ConnState:         observeRuntimeConnections(),
			ReadHeaderTimeout: 5 * time.Second,
		},
	}
	if pprofServer := newPprofServer(config.PprofAddr); pprofServer != nil {
		servers = append(servers, pprofServer)
	}
	return servers
}

func newRuntimeHandler(config runtimeConfig, store *riidoaiserver.Store, aiAgentClient riidoaiserver.AIAgentClientStore, httpTransactions *riidoaiserver.HTTPTransactionMetrics, traceRecorder riidoaiserver.TraceRecorder) http.Handler {
	return newRuntimeServer(config, store, aiAgentClient, httpTransactions, traceRecorder).Handler()
}

func newRuntimeServer(config runtimeConfig, store *riidoaiserver.Store, aiAgentClient riidoaiserver.AIAgentClientStore, httpTransactions *riidoaiserver.HTTPTransactionMetrics, traceRecorder riidoaiserver.TraceRecorder) riidoaiserver.Server {
	return riidoaiserver.NewServer(riidoaiserver.ServerConfig{
		DeveloperReads:           config.DeveloperReads,
		CLIRunReadTokenHash:      config.CLIRunReadTokenHash,
		CLIJobReadTokenHash:      config.CLIJobReadTokenHash,
		SessionWriteAuthorizer:   config.SessionWriteAuthorizer,
		CLIAgentDenied:           cliAgentDenialReporter(config.AIAgentDaemonProfile),
		CLIThreadReadAuthorizer:  config.CLIThreadReadAuthorizer,
		CLIAgentReadAuthorizer:   config.CLIAgentReadAuthorizer,
		CLIInstallationService:   config.CLIInstallationService,
		Assignment:               store,
		AIAgentClient:            aiAgentClient,
		AIAgentProfileThumbnails: config.AIAgentProfileThumbnails,
		TaskContext:              config.TaskContextReader,
		CommentDelivery:          config.CommentDelivery,
		AgentSourceState:         config.AgentSourceState,
		Authorizer:               config.Authorizer,
		WebAllowedOrigins:        config.WebAllowedOrigins,
		HTTPTransactions:         httpTransactions,
		TraceRecorder:            traceRecorder,
		ControlPlaneOwnerGraphQL: controlplaneowner.NewGraphQLHandler(controlplaneowner.NewRuntimeUseCase()),
		LongPollMaxHold:          config.LongPollMaxHold,
		LongPollTick:             config.LongPollTick,
		AssignmentContext:        config.AssignmentContext,
		AssignmentReadScope:      config.AssignmentReadScope,
		AgentCommentCount:        config.AgentCommentCount,
		AgentCommentBackfill:     config.AgentCommentBackfill,
		CommentThreadEarlyLink:   config.CommentThreadEarlyLink,
		// The monolith ignores unknown or unpermitted tasks; a missing route only logs.
		AgentTaskStart: true,
	})
}

// daemonProfileFromEnv normalizes testnet to staging. Never log request data.
func cliAgentDenialReporter(profile string) func(string) {
	if profile != "staging" {
		return nil
	}
	return func(stage string) { slog.Warn("cli_agent_execution_denied", "stage", stage) }
}
