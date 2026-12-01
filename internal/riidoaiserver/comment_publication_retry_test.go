package riidoaiserver

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"
)

func TestCommentPublicationOnlyRetainsTransientTransportFailures(t *testing.T) {
	for _, err := range []error{context.DeadlineExceeded, context.Canceled, fmt.Errorf("snapshot: %w", context.DeadlineExceeded), &url.Error{Op: "Post", URL: "https://fixture.invalid", Err: context.DeadlineExceeded}} {
		if !retryableCommentPublication(err) {
			t.Errorf("transport error was not retryable: %T", err)
		}
	}
	for _, err := range []error{nil, ErrAIAgentMembershipChanged, ErrAuthorizationForbidden, ErrAIAgentNotFound, errors.New("invalid snapshot")} {
		if retryableCommentPublication(err) {
			t.Errorf("definitive rejection was retained: %v", err)
		}
	}
}
