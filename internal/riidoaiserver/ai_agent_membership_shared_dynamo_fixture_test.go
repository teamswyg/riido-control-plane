package riidoaiserver

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// The external boundary is Dynamo HTTP. Both application replicas use their
// native adapters and independent actor/client stores against this keyed table.
type membershipSharedDynamoFixture struct {
	mu                        sync.Mutex
	items                     map[string]map[string]map[string]string
	server                    *httptest.Server
	beforeConnectionCommit    func()
	beforeScopedCommit        func(AIAgentClientSnapshot)
	beforeReceiptQuery        func()
	beforeGenerationRead      func()
	beforeOwnedSnapshotRead   func()
	beforeSnapshotRead        func()
	rejectScopedPublication   bool
	ambiguousScopedCommit     bool
	ambiguousCreationCommit   bool
	loseCreationResponse      bool
	rejectCreation            bool
	beforePublicationRecovery func()
}

type membershipDynamoAction struct {
	TableName                 string                       `json:"TableName"`
	Key                       map[string]map[string]string `json:"Key"`
	Item                      map[string]map[string]string `json:"Item"`
	ConditionExpression       string                       `json:"ConditionExpression"`
	ExpressionAttributeValues map[string]map[string]string `json:"ExpressionAttributeValues"`
}

func newMembershipSharedDynamoFixture(t *testing.T) *membershipSharedDynamoFixture {
	t.Helper()
	f := &membershipSharedDynamoFixture{items: map[string]map[string]map[string]string{}}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.handle(t, w, r)
	}))
	t.Cleanup(f.server.Close)
	return f
}

func membershipDynamoKey(item map[string]map[string]string) string {
	return item["pk"]["S"] + "\x00" + item["sk"]["S"]
}

func runMembershipCommitHook(action *membershipDynamoAction, connection, recovery func()) bool {
	switch {
	case connection != nil && action.ConditionExpression == deviceConnectionCondition:
		connection()
	case recovery != nil && action.ConditionExpression == "assignment_state = :observed_state AND last_event_seq = :observed_seq":
		recovery()
	default:
		return false
	}
	return true
}
