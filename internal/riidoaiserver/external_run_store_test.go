package riidoaiserver

import (
	"errors"
	"testing"
)

func TestExternalRunDurableBriefAndSteps(t *testing.T) {
	store, actor, thread, lease := newExternalSessionFixture(t)
	h := AIAgentTaskThreadHistoryRecord{TaskID: thread.TaskID, ThreadID: thread.ThreadID, AgentID: thread.AgentID, AssignmentID: thread.AssignmentID, RunID: "run", Messages: []AIAgentTaskThreadHistoryMessage{{MessageID: "msg", Body: "source"}}}
	apply := func(action, key string, in runInput) (runView, error) {
		in.RunID = h.RunID
		q := runRequest{SessionWriteTarget: SessionWriteTarget{Action: action, WorkspaceID: actor.WorkspaceID, TaskID: h.TaskID, ThreadID: h.ThreadID, IdempotencyKey: key, LeaseID: lease.LeaseID, ContentDigest: in.digest()}, Input: in}
		return store.externalRun(t.Context(), actor, h, &q)
	}
	ver := 0
	brief := runInput{IfVersion: &ver, Entries: []runEntry{{"decision", "msg", "ship"}}}
	v, err := apply("run-brief-put", "retry", brief)
	if err != nil || v.Version != 1 || len(v.Entries) != 1 {
		t.Fatal("persist brief", v, err)
	}
	replayed, err := apply("run-brief-put", "retry", brief)
	if err != nil || replayed.ObjectID != v.ObjectID || replayed.Version != 1 {
		t.Fatal("replay", replayed, err)
	}
	conflict, err := apply("run-brief-put", "other-key", brief)
	if !errors.Is(err, errRunVersion) || conflict.Version != 1 || len(conflict.Entries) != 1 {
		t.Fatal("reject stale version", conflict, err)
	}
	step, err := apply("run-step-start", "start", runInput{Title: "check"})
	if err != nil || len(step.Steps) != 1 || step.Steps[0].State != "started" {
		t.Fatal("step start", step, err)
	}
	done, err := apply("run-step-done", "done", runInput{Title: "check"})
	if err != nil || done.ObjectID != step.ObjectID || done.Steps[0].State != "done" {
		t.Fatal("step complete", done, err)
	}
	h.Messages = nil
	v, err = store.externalRun(t.Context(), actor, h, nil)
	if err != nil || len(v.Entries) != 0 || len(v.Stale) != 1 || v.Stale[0] != "msg" {
		t.Fatal("deleted source", v, err)
	}
	h.RunID = "next"
	v, err = store.externalRun(t.Context(), actor, h, nil)
	if err != nil || len(v.Steps) != 0 || v.Version != 1 {
		t.Fatal("per-run steps, shared brief version", v, err)
	}
	actor.PrincipalID = "another-user"
	v, err = store.externalRun(t.Context(), actor, h, nil)
	if err != nil || v.Version != 0 || len(v.Stale) != 0 {
		t.Fatal("actor privacy", v, err)
	}
}
