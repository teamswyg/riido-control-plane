package riidoaiserver

import (
	"context"
	"errors"
)

func (s *DynamoDBAssignmentOperationStore) externalRun(ctx context.Context, p AuthorizationResult, t AIAgentTaskThreadHistoryRecord, q *runRequest) (runView, error) {
	if !s.enableExternalSessionFence || !cliInstallationID(p.PrincipalID) || !cliInstallationID(p.WorkspaceID) || !cliInstallationID(t.RunID) || !cliInstallationID(t.TaskID) || !cliInstallationID(t.ThreadID) {
		return runView{}, ErrAuthorizationForbidden
	}
	creds, err := s.credentialsProvider.Credentials(ctx)
	if err != nil {
		return runView{}, err
	}
	rows := runRows{s, creds, externalSessionDigest(p.PrincipalID, p.WorkspaceID, t.TaskID, t.ThreadID), t}
	if q == nil {
		return rows.view(ctx)
	}
	if !q.valid() || q.WorkspaceID != p.WorkspaceID || q.TaskID != t.TaskID || q.ThreadID != t.ThreadID || q.Input.RunID != t.RunID {
		return runView{}, ErrAuthorizationForbidden
	}
	if view, found, e := rows.replay(ctx, *q); found || e != nil {
		return view, e
	}
	lease, err := rows.leaseCheck(ctx, *q)
	if err != nil {
		return runView{}, err
	}
	steps := q.Action != "run-brief-put"
	before, err := rows.read(ctx, steps)
	if err != nil {
		return runView{}, err
	}
	after, id, err := applyRunChange(before, t, *q, s.now().UTC())
	if errors.Is(err, errRunVersion) {
		return rows.conflictingVersion(ctx)
	}
	if err != nil {
		return runView{}, err
	}
	err = rows.commit(ctx, *q, steps, before.Revision, after, id, lease)
	if err != nil {
		if view, found, e := rows.replay(ctx, *q); found || e != nil {
			return view, e
		}
		if isDynamoDBTransactionContention(err) {
			if _, e := rows.leaseCheck(ctx, *q); e != nil {
				return runView{}, e
			}
			if q.Input.IfVersion != nil {
				return rows.conflictingVersion(ctx)
			}
			return runView{}, errExternalSessionRequestConflict
		}
		return runView{}, err
	}
	view, err := rows.view(ctx)
	view.ObjectID = id
	return view, err
}

func (rows runRows) conflictingVersion(ctx context.Context) (runView, error) {
	view, err := rows.view(ctx)
	if err != nil {
		return runView{}, err
	}
	return view, errRunVersion
}
