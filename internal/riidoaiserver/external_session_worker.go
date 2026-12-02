package riidoaiserver

import (
	"context"
	"time"
)

type externalJobAuthority interface {
	authorizeExternalJob(context.Context, externalSessionJob) (string, error)
}

// Start after both durable stores open. Returning stop joins the loop before
// closing the AWS adapters. Other replicas compete via per-job revision CAS.
func StartExternalSessionJobs(store *Store, client AIAgentClientStore, auth SessionWriteAuthorizer) (func(), error) {
	ops, ok := store.operationStore.(*DynamoDBAssignmentOperationStore)
	if !ok || !ops.enableExternalSessionFence {
		if auth != nil {
			return nil, errSessionAuthorityUnavailable
		}
		return func() {}, nil
	}
	history, ok := client.(*PersistentAIAgentClientStore)
	if !ok {
		if auth != nil {
			return nil, errSessionAuthorityUnavailable
		}
		return func() {}, nil
	}
	history.externalMessages = ops
	if auth == nil {
		return func() {}, nil
	}
	authority, ok := auth.(externalJobAuthority)
	if !ok {
		return nil, errSessionAuthorityUnavailable
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		ops.runExternalSessionQueue(ctx, ticker, history, authority)
	}()
	return func() { cancel(); <-done }, nil
}
