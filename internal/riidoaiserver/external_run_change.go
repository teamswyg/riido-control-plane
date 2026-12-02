package riidoaiserver

import (
	"time"
)

func applyRunChange(v runRecord, t AIAgentTaskThreadHistoryRecord, q runRequest, now time.Time) (runRecord, string, error) {
	if !q.valid() || q.Input.RunID != t.RunID {
		return v, "", ErrAuthorizationForbidden
	}
	if q.Action == "run-brief-put" {
		if *q.Input.IfVersion != v.Version {
			return v, "", errRunVersion
		}
		sources := runSources(t)
		entries := make([]sourcedEntry, 0, len(q.Input.Entries))
		for _, e := range q.Input.Entries {
			stamp, ok := sources[e.SourceID]
			if !ok {
				return v, "", ErrAuthorizationForbidden
			}
			entries = append(entries, sourcedEntry{e, stamp})
		}
		v.Entries = entries
		v.Version++
		return v, externalSessionDigest(q.WorkspaceID, q.TaskID, q.ThreadID, "brief"), nil
	}
	for i, step := range v.Steps {
		if step.RunID != t.RunID || step.Title != q.Input.Title || step.State != "started" {
			continue
		}
		if q.Action != "run-step-done" {
			return v, "", errExternalSessionRequestConflict
		}
		v.Steps[i].State = "done"
		v.Steps[i].Updated = now
		return v, step.ID, nil
	}
	if q.Action != "run-step-start" || len(v.Steps) >= 64 {
		return v, "", errExternalSessionRequestConflict
	}
	step := runStep{externalSessionNonce(), t.RunID, q.Input.Title, "started", now}
	v.Steps = append(v.Steps, step)
	return v, step.ID, nil
}
