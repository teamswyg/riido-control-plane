package riidoaiserver

import (
	"testing"
	"time"
)

func TestQuietAssignmentReconciliationBounds(t *testing.T) {
	h := newAssignmentChangeHub()
	now := time.Now()
	h.revision = "v1"
	h.checkedAt = now
	h.healthyAt.Store(now.UnixMilli())
	idle := map[string]string{"a": ""}
	for i := 1; i <= 3; i++ {
		if skip := h.quiet(idle, "v1", now.Add(time.Duration(-i)*5*time.Second)); skip != (i < 3) {
			t.Fatalf("tick %d skipped=%v", i, skip)
		}
	}
	if h.quiet(idle, "older", now) || h.quiet(map[string]string{"a": "queued"}, "v1", now) {
		t.Fatal("skipped changed binding or queued work")
	}
	h.healthyAt.Store(0)
	if h.quiet(idle, "v1", now) {
		t.Fatal("reader failure must fall back")
	}
	if !h.quiet(nil, "v1", now) {
		t.Fatal("unbound devices need no queue scan")
	}
	h.checkedAt = now.Add(-time.Minute)
	if h.quiet(nil, "v1", now) {
		t.Fatal("stale revision must fall back")
	}
}
