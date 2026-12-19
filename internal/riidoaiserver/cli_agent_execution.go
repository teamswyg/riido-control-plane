package riidoaiserver

import (
	"regexp"
	"strings"
)

const cliAgentExecutionPath = "/v1/cli/agent-execution"

type cliAgentExecution struct {
	WorkspaceID  string `json:"workspace_id"`
	TeamID       string `json:"team_id"`
	TaskID       string `json:"task_id"`
	AgentID      string `json:"agent_id"`
	ThreadID     string `json:"thread_id,omitempty"`
	AssignmentID string `json:"assignment_id,omitempty"`
	RunID        string `json:"run_id,omitempty"`
	Action       string `json:"action"`
	Key          string `json:"idempotency_key"`
	Message      string `json:"message,omitempty"`
}

type cliAgentResult struct {
	TaskID       string `json:"task_id"`
	AgentID      string `json:"agent_id"`
	ThreadID     string `json:"thread_id"`
	AssignmentID string `json:"assignment_id"`
	RunID        string `json:"run_id"`
	State        string `json:"assignment_state"`
	Status       string `json:"work_status"`
}

var (
	cliExecutionID  = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9_.:-]{0,255}$`)
	cliExecutionKey = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)
)

func (in cliAgentExecution) valid() bool {
	for _, id := range []string{in.WorkspaceID, in.TeamID, in.TaskID, in.AgentID} {
		if !cliExecutionID.MatchString(id) {
			return false
		}
	}
	if !cliExecutionKey.MatchString(in.Key) || len(in.Message) > 16000 || strings.ContainsRune(in.Message, 0) {
		return false
	}
	message := strings.TrimSpace(in.Message)
	if in.Action == "agent-start" {
		return in.ThreadID == "" && in.AssignmentID == "" && in.RunID == "" && message != ""
	}
	if !cliExecutionID.MatchString(in.ThreadID) || !cliExecutionID.MatchString(in.AssignmentID) || !cliExecutionID.MatchString(in.RunID) {
		return false
	}
	return (in.Action == "agent-send" && message != "") || (in.Action == "agent-stop" && in.Message == "")
}

func (in cliAgentExecution) target() SessionWriteTarget {
	thread := in.ThreadID
	if in.Action == "agent-start" {
		thread = in.AgentID
	}
	return SessionWriteTarget{
		WorkspaceID: in.WorkspaceID, TaskID: in.TaskID, ThreadID: thread, Action: in.Action, IdempotencyKey: in.Key,
		ContentDigest: externalSessionDigest(in.TeamID, in.AgentID, in.ThreadID, in.AssignmentID, in.RunID, in.Message),
	}
}

func (in cliAgentExecution) requestID() string {
	return "personal-cli:" + in.Action + ":" + in.Key
}
