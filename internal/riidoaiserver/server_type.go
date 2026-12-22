package riidoaiserver

import (
	"net/http"
	"time"
)

type ServerConfig struct {
	DeveloperReads           *DeveloperReadVerifier
	CLIRunReadTokenHash      [32]byte
	CLIJobReadTokenHash      [32]byte
	SessionWriteAuthorizer   SessionWriteAuthorizer
	CLIAgentDenied           func(stage string)
	CLIThreadReadAuthorizer  RequestAuthorizer
	CLIAgentReadAuthorizer   RequestAuthorizer
	CLIInstallationService   CLIInstallationServiceConfig
	CommentDelivery          CommentDeliveryConfig
	AgentSourceState         AgentSourceStateConfig
	Authorizer               RequestAuthorizer
	AgentCatalogStore        AgentCatalogStore
	AIAgentClient            AIAgentClientStore
	AIAgentProfileThumbnails AIAgentProfileThumbnailUploadService
	DeviceCredentials        DeviceCredentialStore
	Assignment               AssignmentStore
	TaskContext              AIAgentTaskContextReader
	ProviderStatus           ProviderStatusStore
	ProviderRead             ProviderStatusReader
	WebAllowedOrigins        []string
	HTTPTransactions         *HTTPTransactionMetrics
	TraceRecorder            TraceRecorder
	ControlPlaneOwnerGraphQL http.Handler
	// LongPollMaxHold caps how long a daemon claim poll (PollRequest.WaitMs) may
	// be held open. Zero applies the default (25s). Must stay well under the ALB
	// idle timeout (60s default) and the http.Server write/idle timeouts (unset).
	LongPollMaxHold time.Duration
	// LongPollTick is the fallback re-evaluation interval during a held poll. It
	// bounds cross-instance discovery latency (an assignment queued on another
	// control-plane instance). Zero applies the default (2s).
	LongPollTick time.Duration
	// AIAgentGlobalReconcileMinInterval coalesces workspace-wide AI Agent
	// projection repair. Task-scoped action/read repair still runs per request.
	AIAgentGlobalReconcileMinInterval time.Duration
	// AssignmentContext stores per-assignment task context snapshots and read
	// records for the Riido CLI. Nil disables capture and the daemon endpoint.
	AssignmentContext   AssignmentContextStore
	AssignmentReadScope bool
	// AgentMentionPrecheck, when set (RIID-5892), adds mention-policy reasons
	// to the live agent directory; the mention-time check stays authoritative.
	AgentMentionPrecheck AgentMentionPrecheck
	// AgentCommentCount (RIID-5842) pushes each task's visible Agent message
	// count to the monolith after conversation changes. Enable it only after the
	// monolith serves PUT /internal/agent-comment-counts. AgentCommentBackfill
	// additionally pushes every task once in the background after startup.
	AgentCommentCount    bool
	AgentCommentBackfill bool
	// AgentTaskStart (RIID-9332) reports run starts to the monolith; the binary enables it.
	AgentTaskStart         bool
	CommentThreadEarlyLink bool // RIID-9389: enable only once every replica runs this version.
}

type Server struct {
	commentReactions         *commentReactionDispatcher
	assignment               AssignmentStore
	agentCatalog             AgentCatalogStore
	aiAgent                  AIAgentClientStore
	aiAgentProfileThumbnails AIAgentProfileThumbnailUploadService
	daemonRuntime            AIAgentDaemonRuntimeStore
	taskContext              AIAgentTaskContextReader
	provider                 ProviderStatusStore
	providerRead             ProviderStatusReader
	devices                  DeviceCredentialStore
	aiAgentGlobalReconcile   *aiAgentGlobalReconcileGate
	taskAgentExecutionGate   taskAgentExecutionGate
	agentCommentCounts       *agentCommentCountDispatcher
	config                   ServerConfig
}
