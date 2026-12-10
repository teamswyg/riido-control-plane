package riidoaiserver

import (
	"net/http"
	"time"
)

// Deliberate public projection: no execution context, native session, grants,
// requested-by/owner identities, failure diagnostics, or streaming credentials.
type developerThread struct {
	ThreadID        string               `json:"thread_id"`
	ConversationID  string               `json:"conversation_id"`
	ParentThreadID  string               `json:"parent_thread_id,omitempty"`
	TaskID          string               `json:"task_id"`
	AgentID         string               `json:"agent_id"`
	WorkStatus      AgentWorkStatus      `json:"work_status"`
	AssignmentState AgentAssignmentState `json:"assignment_state"`
	StartedAt       time.Time            `json:"started_at,omitzero"`
	CompletedAt     time.Time            `json:"completed_at,omitzero"`
}

type developerMessage struct {
	MessageID      string                       `json:"message_id"`
	Role           AIAgentTaskThreadMessageRole `json:"role"`
	Body           string                       `json:"body,omitempty"`
	ResultMessage  string                       `json:"result_message,omitempty"`
	DisplayMessage string                       `json:"display_message,omitempty"`
	ObservedAt     time.Time                    `json:"observed_at,omitzero"`
}

func developerThreadSummary(thread AIAgentTaskThreadHistoryRecord) developerThread {
	return developerThread{thread.ThreadID, thread.ConversationID, thread.ParentThreadID, thread.TaskID, thread.AgentID, thread.WorkStatus, thread.AssignmentState, thread.StartedAt, thread.CompletedAt}
}

func (s Server) writeDeveloperThreads(w http.ResponseWriter, r *http.Request, principal AuthorizationResult, target developerReadTarget) {
	history, err := s.aiAgent.ListAIAgentTaskThreadHistory(r.Context(), principal, target.task)
	if err != nil || r.Context().Err() != nil {
		writeError(w, http.StatusServiceUnavailable, "developer reads are unavailable")
		return
	}
	result := developerReadEnvelope(target)
	if target.id != "" {
		for _, thread := range history.Threads {
			if thread.ThreadID != target.id || thread.TaskID != target.task {
				continue
			}
			start, end, next := developerReadPage(len(thread.Messages), target.page)
			messages := make([]developerMessage, 0, end-start)
			for _, item := range thread.Messages[start:end] {
				messages = append(messages, developerMessage{item.MessageID, item.Role, item.Body, item.ResultMessage, item.DisplayMessage, item.ObservedAt})
			}
			result["thread"], result["messages"], result["total"], result["next_cursor"] = developerThreadSummary(thread), messages, len(thread.Messages), next
			writeJSON(w, http.StatusOK, result)
			return
		}
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	threads := make([]developerThread, 0, len(history.Threads))
	for _, thread := range history.Threads {
		if thread.TaskID == target.task {
			threads = append(threads, developerThreadSummary(thread))
		}
	}
	start, end, next := developerReadPage(len(threads), target.page)
	result["threads"], result["total"], result["next_cursor"] = threads[start:end], len(threads), next
	writeJSON(w, http.StatusOK, result)
}
