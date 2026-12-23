package riidoaiserver

import (
	"context"
	"errors"
	"strings"
)

// This is only a fast path. Absence on this replica never establishes
// ownership: the journal, verified evidence and membership fence do that.
func (s *DevelopmentAIAgentClientStore) hasPublishedExecution(event TaskEvent) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, row := range s.taskThreads[event.TaskID] {
		if row.AssignmentID == event.AssignmentID && row.AgentID == event.AgentID {
			return row.SourceCommentID != "" || row.RunID != "run-"+event.AssignmentID
		}
	}
	return false
}

// An execution can outlive the HTTP request that created it. Reuse only
// the publication half of delivery before projecting its first event.
// Never enqueue work or accept a source ID supplied by the daemon.
func (s Server) ensureEventCommentPublication(ctx context.Context, event TaskEvent) error {
	if s.config.CommentDelivery.Key == "" || !strings.HasPrefix(event.AssignmentID, "asn-request-") {
		return nil
	}
	local, ok := s.aiAgent.(interface{ hasPublishedExecution(TaskEvent) bool })
	if !ok || local.hasPublishedExecution(event) {
		return nil
	}
	reader, ok := s.assignment.(AssignmentProjectionReader)
	if !ok {
		return nil
	}
	projection, found, err := reader.LoadAssignmentProjection(ctx, event.AssignmentID)
	if err != nil || !found {
		return err
	}
	run := projection.Assignment
	id, comment := strings.CutPrefix(run.RequestID, "comment:")
	if !comment || id == "" || run.ID != event.AssignmentID || run.TaskID != event.TaskID || run.AgentID != event.AgentID {
		return nil
	}
	release, err := s.taskAgentExecutionGate.beginPublication(ctx, run.TaskID)
	if err != nil {
		return err
	}
	defer release()
	if local.hasPublishedExecution(event) {
		return nil
	}
	principal := AuthorizationResult{WorkspaceID: run.WorkspaceID, PrincipalID: run.CreatedBy}
	req := AssignAIAgentTaskRequest{AgentID: run.AgentID, RequestID: run.RequestID, RecoveryPolicy: run.RecoveryPolicy}
	if taskRequestReceiptKey(principal, run.TaskID, req) != run.ID {
		return ErrAIAgentTaskThreadConflict
	}
	if _, exists, lookupErr := s.findTaskRequestReceipt(ctx, principal, run.TaskID, req); exists || lookupErr != nil {
		return lookupErr
	}
	evidence, err := s.readCommentDeliveryEvidence(ctx, id)
	if errors.Is(err, ErrAuthorizationForbidden) {
		return nil
	} // deleted or inaccessible source
	if err != nil {
		return err
	}
	if evidence.TaskID != run.TaskID || evidence.AgentID != run.AgentID || evidence.WorkspaceID != run.WorkspaceID || evidence.PrincipalID != run.CreatedBy {
		return ErrAIAgentTaskThreadConflict
	}
	req.Instruction, req.SourceCommentID = evidence.Body, evidence.CommentID
	req.VerifiedTaskContext, req.commentInvocation = &evidence.Context, newCommentInvocation(evidence)
	_, _, err = s.restoreDurableCommentPublication(ctx, principal, evidence, req)
	return err
}
