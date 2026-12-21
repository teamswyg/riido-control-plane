package riidoaiserver

import "time"

type AgentClientListResponse struct {
	runtimeView   *DevelopmentAIAgentClientStore
	Bootstrap     *ClientBootstrapResponse `json:"bootstrap,omitempty"`
	SchemaVersion string                   `json:"schema_version"`
	Agents        []AgentClientRecord      `json:"agents"`
	// Request-scoped projection for the authorized directory only; never wire or persistence data.
	agentDaemonLastSeenAt map[string]time.Time `json:"-"`
}
