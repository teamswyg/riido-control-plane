package riidoaiserver

import (
	"errors"
	"testing"
	"time"
)

func TestExternalSessionRequiresExplicitReleaseAfterExpiry(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	current, err := (externalSessionOwner{}).transition(externalSessionRequest{Operation: externalSessionLink}, "owner", now)
	if err != nil || !current.valid() || !current.Lease.ExpiresAt.Equal(now.Add(10*time.Minute)) {
		t.Fatal("link", err)
	}
	heartbeat := externalSessionRequest{Operation: externalSessionHeartbeat, LeaseID: current.Lease.LeaseID}
	if _, err = current.transition(heartbeat, "someone-else", now); !errors.Is(err, errExternalSessionLost) {
		t.Fatal("owner scope", err)
	}
	renewed, err := current.transition(heartbeat, "owner", now.Add(time.Minute))
	if err != nil || renewed.Revision == current.Revision || renewed.Lease.LeaseID != current.Lease.LeaseID {
		t.Fatal("heartbeat", err)
	}
	atExpiry := renewed.Lease.ExpiresAt
	if _, err = renewed.transition(heartbeat, "owner", atExpiry); !errors.Is(err, errExternalSessionLost) {
		t.Fatal("expiry renew", err)
	}
	if _, err = renewed.transition(externalSessionRequest{Operation: externalSessionLink}, "another", atExpiry); !errors.Is(err, errExternalSessionBusy) {
		t.Fatal("expired lease stolen", err)
	}
	if err = (*DynamoDBAssignmentOperationStore)(nil).nativeSessionAvailable(t.Context(), renewed, AWSCredentials{}); !errors.Is(err, errExternalSessionBusy) {
		t.Fatal("expired lease resumed", err)
	}
	release := heartbeat
	release.Operation = externalSessionRelease
	ended, err := renewed.transition(release, "owner", atExpiry)
	if err != nil || ended.Lease.State != "released" {
		t.Fatal("release", err)
	}
	relinked, err := ended.transition(externalSessionRequest{Operation: externalSessionLink}, "another", atExpiry)
	if err != nil || relinked.Lease.LeaseID == renewed.Lease.LeaseID || relinked.Binding != "another" {
		t.Fatal("relink", err)
	}
	if _, err = relinked.transition(release, "owner", atExpiry); !errors.Is(err, errExternalSessionLost) {
		t.Fatal("stale release", err)
	}
}

func TestExternalSessionOwnershipCASAndIdentity(t *testing.T) {
	key := externalSessionOwnerKey("codex", "native")
	owner := externalSessionOwner{Revision: "first", NativeAssignmentID: "asn"}
	created, err := externalSessionOwnerPut("table", key, externalSessionOwner{}, owner)
	if err != nil {
		t.Fatal(err)
	}
	create := created.Put
	replaced, err := externalSessionOwnerPut("table", key, owner, externalSessionOwner{Revision: "second", NativeAssignmentID: "asn2"})
	if err != nil {
		t.Fatal(err)
	}
	replace := replaced.Put
	if create.ConditionExpression != "attribute_not_exists(pk)" || replace.ExpressionAttributeValues[":expected"]["S"] != "first" || create.Item["pk"]["S"] != replace.Item["pk"]["S"] {
		t.Fatal("owner CAS")
	}
	if _, ok := create.Item[assignmentContextTTLAttribute]; ok {
		t.Fatal("ownership must survive expiry")
	}
	action := SessionWriteTarget{WorkspaceID: "workspace", TaskID: "task", ThreadID: "thread", Action: "link", IdempotencyKey: "request"}
	changed := action
	changed.ThreadID = "other"
	if action.digest() == changed.digest() {
		t.Fatal("ticket crossed threads")
	}
}
