package riidoaiserver

import (
	"context"
	"sort"
	"strings"
)

type pendingCommentInvocationReader interface {
	listPendingCommentInvocations(context.Context, string, int) ([]TaskEvent, string, error)
}

// Enumerate only explicitly retained requests. Missing outcomes and old failed
// notices are never retroactive work. Cursor rotation prevents a busy target
// from starving requests beyond the bounded batch.
func (s *DevelopmentAIAgentClientStore) listPendingCommentInvocations(ctx context.Context, after string, limit int) ([]TaskEvent, string, error) {
	if err := ctx.Err(); err != nil {
		return nil, after, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	byID := map[string]TaskEvent{}
	for _, threads := range s.taskThreads {
		for _, th := range threads {
			call := th.CommentInvocation
			if call == nil || th.AssignmentState != AgentAssignmentStateCompleted || !call.matchesConversation(th) || call.Outcomes["policy"] != "" {
				continue
			}
			for key, outcome := range call.Outcomes {
				if !strings.HasPrefix(key, "target:") || outcome != commentInvocationPending {
					continue
				}
				byID[th.ThreadID] = TaskEvent{Type: EventAssignmentCompleted, State: AssignmentCompleted, TaskID: th.TaskID, AssignmentID: th.AssignmentID, AgentID: th.AgentID, WorkspaceID: call.WorkspaceID, CreatedBy: call.PrincipalID, At: th.CompletedAt}
				break
			}
		}
	}
	ids := make([]string, 0, len(byID))
	for id := range byID {
		if id > after {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	if limit <= 0 {
		limit = 32
	}
	next := ""
	if len(ids) > limit {
		ids = ids[:limit]
		next = ids[len(ids)-1]
	}
	events := make([]TaskEvent, 0, len(ids))
	for _, id := range ids {
		events = append(events, byID[id])
	}
	return events, next, nil
}

func (s *PersistentAIAgentClientStore) listPendingCommentInvocations(ctx context.Context, after string, limit int) ([]TaskEvent, string, error) {
	if err := s.lockOperationContext(ctx); err != nil {
		return nil, after, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadSnapshot(ctx); err != nil {
		return nil, after, err
	}
	return s.DevelopmentAIAgentClientStore.listPendingCommentInvocations(ctx, after, limit)
}
