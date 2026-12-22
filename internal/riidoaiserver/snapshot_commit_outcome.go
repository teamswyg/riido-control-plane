package riidoaiserver

import "errors"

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

// snapshotSaveMayHaveCommitted reports a failed save that may still have
// committed. Every other failure, such as one before the write was sent,
// certainly did not.
func snapshotSaveMayHaveCommitted(err error) bool {
	var unknown snapshotCommitUnknownError
	return errors.As(err, &unknown)
}
