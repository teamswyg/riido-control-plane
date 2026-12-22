package riidoaiserver

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
)

// snapshotCommitUnknownError marks a save whose write may have reached the
// store before its outcome was lost, such as a dropped commit response.
type snapshotCommitUnknownError struct{ err error }

func (e snapshotCommitUnknownError) Error() string { return e.err.Error() }
func (e snapshotCommitUnknownError) Unwrap() error { return e.err }

func markSnapshotCommitUnknown(err error) error {
	if err == nil {
		return nil
	}
	return snapshotCommitUnknownError{err: err}
}

// markSentSnapshotWriteFailure marks a sent write's failure unless the store
// answered with a client error, which rejects the request before it applies.
func markSentSnapshotWriteFailure(err error) error {
	var apiErr awsJSONAPIError
	if errors.As(err, &apiErr) && apiErr.statusCode < http.StatusInternalServerError {
		return err
	}
	return markSnapshotCommitUnknown(err)
}

// snapshotSaveMayHaveCommitted reports a failed save that may still have
// committed. Every other failure, such as one before the write was sent,
// certainly did not.
func snapshotSaveMayHaveCommitted(err error) bool {
	var unknown snapshotCommitUnknownError
	return errors.As(err, &unknown)
}

type snapshotWriteSentKey struct{}

// withSnapshotWriteTracking lets a save report whether it sent its write, so
// a caller whose wait was cut short knows if the commit can have happened.
func withSnapshotWriteTracking(ctx context.Context) (context.Context, *atomic.Bool) {
	sent := &atomic.Bool{}
	return context.WithValue(ctx, snapshotWriteSentKey{}, sent), sent
}

// markSnapshotWriteSent records that the save is about to send its write.
func markSnapshotWriteSent(ctx context.Context) {
	if sent, ok := ctx.Value(snapshotWriteSentKey{}).(*atomic.Bool); ok {
		sent.Store(true)
	}
}
