package riidoaiserver

import "testing"

func TestWorkspaceProfileReadQueueClosesBeforeLoad(t *testing.T) {
	var queue workspaceProfileReadQueue
	first, leader := queue.join(workspaceProfileRead{})
	if !leader {
		t.Fatal("first request did not lead")
	}
	follower, leader := queue.join(workspaceProfileRead{})
	if leader || follower != first {
		t.Fatal("second request did not join pending group")
	}
	readers := queue.close(first)
	next, leader := queue.join(workspaceProfileRead{})
	if !leader || next == first || len(readers) != 2 {
		t.Fatal("new request joined a group after its read started")
	}
	if readers := queue.close(next); len(readers) != 1 {
		t.Fatalf("next group has %d requests", len(readers))
	}
}

func TestWorkspaceProfileReadQueueBoundsGroupSize(t *testing.T) {
	var queue workspaceProfileReadQueue
	first, _ := queue.join(workspaceProfileRead{})
	for range maxWorkspaceProfileReadGroup - 1 {
		group, lead := queue.join(workspaceProfileRead{})
		if lead || group != first {
			t.Fatal("request inside limit did not join group")
		}
	}
	next, lead := queue.join(workspaceProfileRead{})
	if !lead || next == first || len(queue.close(first)) != maxWorkspaceProfileReadGroup {
		t.Fatal("request above limit joined a full group")
	}
}
