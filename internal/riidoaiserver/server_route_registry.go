package riidoaiserver

import "net/http"

type serverRoute struct {
	pattern string
	handler func(Server, http.ResponseWriter, *http.Request)
}

func registerServerRoutes(mux *http.ServeMux, s Server) {
	for _, route := range serverRoutes {
		mux.HandleFunc(route.pattern, func(w http.ResponseWriter, r *http.Request) {
			route.handler(s, w, r)
		})
	}
}

func (s Server) handleControlPlaneOwnerGraphQL(w http.ResponseWriter, r *http.Request) {
	if s.config.ControlPlaneOwnerGraphQL == nil {
		writeError(w, http.StatusServiceUnavailable, "control-plane owner GraphQL is not configured")
		return
	}
	s.config.ControlPlaneOwnerGraphQL.ServeHTTP(w, r)
}

var serverRoutes = []serverRoute{
	{"/v1/developer/workspaces/", Server.handleDeveloperReads},
	{"POST " + externalJobLookupPath, Server.handleExternalJob},
	{"POST " + externalJobCancelPath, Server.handleExternalJob},
	{"POST /internal/cli/run-record", Server.handleRunRead},
	{"POST /v1/cli/agent-execution", Server.handleExternalSession},
	{"POST /v1/cli/run-record", Server.handleExternalSession},
	{"POST /v1/cli/session-push", Server.handleExternalSession},
	{"POST /v1/cli/session-leases", Server.handleExternalSession},
	{"/healthz", Server.handleHealth},
	{"/readyz", Server.handleReady},
	{"/owner/graphql", Server.handleControlPlaneOwnerGraphQL},
	{"/metrics", Server.handleMetrics},
	{"/v2/desktop/workspaces/", Server.handleDesktopWorkspaceRoutes},
	{"/v2/client/workspaces/", Server.handleAIAgentClientWorkspaceRoutes},
	{"/v3/client/workspaces/", Server.handleAIAgentClientWorkspaceRoutes},
	{"/v1/cli/workspaces/", Server.handleCLIAgentDirectory},
	{"/v1/client/ai-agent/bootstrap", Server.handleAIAgentClientBootstrap},
	{"/v1/client/ai-agent/devices", Server.handleAIAgentClientDevices},
	{"/v1/client/ai-agent/devices/", Server.handleAIAgentClientDeviceRoutes},
	{"/v1/client/ai-agent/onboarding/fixtures", Server.handleAIAgentClientOnboardingFixtures},
	{"/v1/client/ai-agent/onboarding/fixtures/", Server.handleAIAgentClientOnboardingFixtures},
	{"/v1/client/ai-agent/profile-thumbnails/uploads", Server.handleAIAgentClientProfileThumbnailUpload},
	{"/v1/client/ai-agent/agent-assignments/", Server.handleAIAgentClientAgentAssignments},
	{"/v1/client/ai-agent/tasks/", Server.handleAIAgentClientTasks},
	{"/v1/client/ai-agent/threads/", Server.handleAIAgentClientThreads},
	{"/v1/client/ai-agent/runs/", Server.handleAIAgentClientRuns},
	{"/v1/client/ai-agent/agents", Server.handleAIAgentClientAgents},
	{"/v1/client/ai-agent/agents/", Server.handleAIAgentClientAgents},
	{"/v1/client/ai-agent/events", Server.handleAIAgentClientEvents},
	{"POST /v1/internal/cli-installations/link-intents", Server.handleCLIInstallationIntent},
	{"POST /v1/internal/cli-installations/link-intent-evidence", Server.handleCLIInstallationIntentEvidence},
	{"POST /v1/internal/cli-installations/policy", Server.handleCLIInstallationPolicy},
	{"POST /v1/internal/cli-installations/link-receipts", Server.handleCLIInstallationReceipt},
	{"POST /v1/internal/cli-installations/link-intent-retirements", Server.handleCLIInstallationRetirement},
	{"POST /v1/daemon/cli-installation-links/{intent_id}/confirm", Server.handleCLIInstallationConfirm},
	{"POST /v1/internal/cli-installations/device-bootstraps", Server.handleDeviceBootstrapCreate},
	{"POST /v1/daemon/device-bootstraps/{transition_id}/{operation}", Server.handleDeviceBootstrapOperation},
	{"POST /v1/daemon/execution-claims/{assignment_id}/termination", Server.handleExecutionTermination},
	{"POST /v1/daemon/runtime-presence", Server.handleDaemonPresence},
	{"/v1/daemon/runtime-snapshot", Server.handleDaemonRuntimeSnapshot},
	{"/v1/daemon/agent-bindings", Server.handleDaemonAgentBindings},
	{"/v1/daemon/assignment-events", Server.handleDaemonAssignmentEvents},
	{"/v1/agent-catalog", Server.handleAgentCatalog},
	{"/v1/agent-catalog/", Server.handleAgentCatalog},
	{"/v1/component-tasks/", Server.handleComponentTasks},
	{"/v1/agents/", Server.handleAgents},
}
