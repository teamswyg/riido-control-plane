package riidoaiserver

import "context"

// This state is owned by one authorized stream. Share neither user views
// nor permission decisions between streams. The full projection has already
// checked these parts against the current transaction before we use the key.
type streamHistoryKey struct {
	workspace, agents, members, threads, messages string
}
type (
	streamReadKey struct{}
	streamRead    struct {
		previous      *DevelopmentAIAgentClientStore
		last, current streamHistoryKey
		reused        bool
	}
)

func (r *streamRead) observe(workspace string, hashes map[string]string) {
	r.current = streamHistoryKey{
		workspace: workspace,
		agents:    hashes[dynamoDBAIAgentClientSnapshotPartAgents],
		members:   hashes[dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships],
		threads:   hashes[dynamoDBAIAgentClientSnapshotPartTaskThreads],
		messages:  hashes[dynamoDBAIAgentClientSnapshotPartTaskThreadMessages],
	}
}

func restoreStreamView(ctx context.Context, view *DevelopmentAIAgentClientStore, snapshot AIAgentClientSnapshot, kind aiAgentReadProjection) error {
	r, _ := ctx.Value(streamReadKey{}).(*streamRead)
	if kind != agentReadSync || r == nil || r.previous == nil || r.current != r.last ||
		r.current.threads == "" || r.current.agents == "" || r.current.messages == "" || r.current.members == "" ||
		snapshot.TaskAgentMemberships == nil {
		return view.restoreAgentReadSnapshot(snapshot, kind)
	}
	// Transfer only this stream's private rows. Devices, liveness, bindings,
	// memberships and agent visibility are always restored from this read.
	snapshot.TaskThreads = nil
	snapshot.TaskThreadMessages = nil
	if err := view.restoreAgentReadSnapshot(snapshot, kind); err != nil {
		return err
	}
	view.taskThreads = r.previous.taskThreads
	view.taskThreadMessages = r.previous.taskThreadMessages
	r.reused = true
	return nil
}
