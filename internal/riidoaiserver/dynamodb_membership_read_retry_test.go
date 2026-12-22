package riidoaiserver

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

const membershipReadConflict = `{"__type":"com.amazonaws.dynamodb.v20120810#TransactionCanceledException","CancellationReasons":[{"Code":"None"},{"Code":"TransactionConflict"}]}`

// Fail only the atomic read. The real policy, credential validation and final
// link and execution checks still run against the lifecycle fixture.
func failMembershipReads(t *testing.T, s *DynamoDBAIAgentClientSnapshot, failures int, body string) *int {
	t.Helper()
	original := s.httpClient
	client := *original
	transport := client.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	reads := 0
	client.Transport = transferTestTransport(func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("X-Amz-Target") == dynamoDBSnapshotTransactGetTarget {
			reads++
			if reads <= failures {
				_ = req.Body.Close()
				return &http.Response{StatusCode: http.StatusBadRequest, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
			}
		}
		return transport.RoundTrip(req)
	})
	s.httpClient = &client
	t.Cleanup(func() { s.httpClient = original })
	return &reads
}

func TestCLIInstallationPolicyRetriesMembershipReadConflict(t *testing.T) {
	f := newCoverageLifecycleFixture(t, "codex")
	f.link(t)
	reads := failMembershipReads(t, f.devices.snapshotStore.(*DynamoDBAIAgentClientSnapshot), 1, membershipReadConflict)
	got := f.policy(t, "allowed")
	if *reads != 2 || got.CoverageID != f.enrollment.ExecutionCoverageGeneration {
		t.Fatalf("reads=%d, expected one retry and current coverage", *reads)
	}
}

func TestCLIInstallationPolicyPersistentMembershipConflictFailsClosed(t *testing.T) {
	f := newCoverageLifecycleFixture(t, "codex")
	f.link(t)
	reads := failMembershipReads(t, f.devices.snapshotStore.(*DynamoDBAIAgentClientSnapshot), 10, membershipReadConflict)
	body := struct {
		SchemaVersion string `json:"schema_version"`
		cliInstallationIdentity
	}{cliInstallationPolicySchema, f.cli.request.cliInstallationIdentity}
	response := f.post(t, "/v1/internal/cli-installations/policy", body, "service", "")
	if response.Code != http.StatusServiceUnavailable || *reads != 3 || strings.Contains(response.Body.String(), "TransactionConflict") {
		t.Fatalf("status=%d reads=%d", response.Code, *reads)
	}
}

func TestMembershipReadPermanentFailure(t *testing.T) {
	for name, body := range map[string]string{
		"invalid":   `{"__type":"ValidationException"}`,
		"denied":    `{"__type":"AccessDeniedException"}`,
		"unknown":   `{"__type":"TransactionCanceledException"}`,
		"mixed":     `{"__type":"TransactionCanceledException","CancellationReasons":[{"Code":"TransactionConflict"},{"Code":"ValidationError"}]}`,
		"condition": `{"__type":"TransactionCanceledException","CancellationReasons":[{"Code":"ConditionalCheckFailed"}]}`,
		"malformed": "bad response",
	} {
		t.Run(name, func(t *testing.T) {
			f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
			defer f.close()
			reads := failMembershipReads(t, f.store, 3, body)
			if _, ok, err := f.store.loadDeviceHeartbeatSnapshot(t.Context()); err == nil || ok || *reads != 1 {
				t.Fatalf("found=%v reads=%d err=%v", ok, *reads, err)
			}
		})
	}
}

func TestMembershipReadAlreadyCanceled(t *testing.T) {
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
	defer f.close()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := f.store.readMembershipCommit(ctx, nil, AWSCredentials{})
	if !errors.Is(err, context.Canceled) || len(f.requests) != 0 {
		t.Fatalf("unexpected read after cancellation: %v", err)
	}
}

func TestMembershipReadBeforeSaveRetriesWithoutRepeatingWrite(t *testing.T) {
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
	defer f.close()
	credentials, err := f.store.credentialsProvider.Credentials(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	reads := failMembershipReads(t, f.store, 2, membershipReadConflict)
	items, err := f.store.readMembershipCommit(t.Context(), nil, credentials)
	if err != nil || items != nil || *reads != 3 {
		t.Fatalf("initial committed read: attempts=%d err=%v", *reads, err)
	}
	if len(f.requests) != 1 || (<-f.requests).header.Get("X-Amz-Target") != dynamoDBSnapshotTransactGetTarget {
		t.Fatal("expected only the final atomic read to reach the store")
	}
}
