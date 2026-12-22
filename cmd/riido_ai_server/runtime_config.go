package main

import (
	"time"

	"github.com/teamswyg/riido-control-plane/internal/riidoaiserver"
)

type runtimeConfig struct {
	DeveloperReads              *riidoaiserver.DeveloperReadVerifier
	CLIRunReadTokenHash         [32]byte
	CLIJobReadTokenHash         [32]byte
	SessionWriteAuthorizer      riidoaiserver.SessionWriteAuthorizer
	CLIThreadReadAuthorizer     riidoaiserver.RequestAuthorizer
	CLIAgentReadAuthorizer      riidoaiserver.RequestAuthorizer
	ExecutionCoverageEnrollment bool
	CLIInstallationService      riidoaiserver.CLIInstallationServiceConfig
	CommentDelivery             riidoaiserver.CommentDeliveryConfig
	AgentSourceState            riidoaiserver.AgentSourceStateConfig
	AssignmentSnapshotStore     riidoaiserver.SnapshotStore

	Addr                     string
	ShutdownTimeout          time.Duration
	Authorizer               riidoaiserver.RequestAuthorizer
	ReviewProvision          *riidoaiserver.ReviewAccountProvisioning
	MetricsLogInterval       time.Duration
	PprofAddr                string
	Tracing                  tracingRuntimeConfig
	WebAllowedOrigins        []string
	AssignmentActiveLease    time.Duration
	LongPollMaxHold          time.Duration
	LongPollTick             time.Duration
	AIAgentClientDev         bool
	AIAgentClientStore       riidoaiserver.AIAgentClientSnapshotStore
	AIAgentClientMetrics     *riidoaiserver.AIAgentClientPersistenceMetrics
	AIAgentDaemonProfile     string
	DaemonClientPolicy       riidoaiserver.DaemonClientCompatibilityPolicy
	AIAgentSnapshotReload    time.Duration
	AIAgentHeartbeatSave     time.Duration
	AIAgentProfileThumbnails riidoaiserver.AIAgentProfileThumbnailUploadService
	AssignmentOperationStore riidoaiserver.AssignmentOperationStore
	AssignmentOutbox         riidoaiserver.EventSink
	TaskContextReader        riidoaiserver.AIAgentTaskContextReader
	AssignmentContext        riidoaiserver.AssignmentContextStore
	AssignmentReadScope      bool
	// RIID-5842: push Agent comment counts to the monolith; backfill all tasks once.
	AgentCommentCount    bool
	AgentCommentBackfill bool
	// RIID-9389: place early Agent replies in their comment; off until all replicas update.
	CommentThreadEarlyLink bool
}

func closeRuntimeConfig(config runtimeConfig) {
	closeIfSupported(config.AIAgentClientStore)
	closeIfSupported(config.AssignmentOperationStore)
	closeIfSupported(config.AssignmentOutbox)
}

func closeIfSupported(value any) {
	if closer, ok := value.(interface{ Close() error }); ok {
		_ = closer.Close()
	}
}
