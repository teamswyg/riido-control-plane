package riidoaiserver

import (
	"context"
	"sync/atomic"
)

func (s *DynamoDBAIAgentClientSnapshot) waitLoadReply(ctx context.Context, reply <-chan dynamoDBAIAgentClientSnapshotLoadResult) (AIAgentClientSnapshot, bool, error) {
	select {
	case result := <-reply:
		return result.snapshot, result.ok, result.err
	case <-s.done:
		return AIAgentClientSnapshot{}, false, errDynamoDBAIAgentClientSnapshotClosed()
	case <-ctx.Done():
		return AIAgentClientSnapshot{}, false, ctx.Err()
	}
}

// waitErrorReply waits for a save the store goroutine already accepted. A
// wait cut short leaves the outcome unknown once the save sent its write;
// before that the cancelled save cannot send it.
func (s *DynamoDBAIAgentClientSnapshot) waitErrorReply(ctx context.Context, reply <-chan error, sent *atomic.Bool) error {
	interrupted := func(err error) error {
		if sent != nil && sent.Load() {
			return markSnapshotCommitUnknown(err)
		}
		return err
	}
	select {
	case err := <-reply:
		return err
	case <-s.done:
		return interrupted(errDynamoDBAIAgentClientSnapshotClosed())
	case <-ctx.Done():
		return interrupted(ctx.Err())
	}
}
