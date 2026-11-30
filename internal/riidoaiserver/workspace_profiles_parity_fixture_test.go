package riidoaiserver

import (
	"fmt"
	"time"
)

func workspaceProfilesParitySnapshot(now time.Time, mode string) AIAgentClientSnapshot {
	s := snapshotTestRecord(now)
	s.Agents = append(s.Agents, []AgentClientRecord{
		{AgentID: "public", WorkspaceID: s.WorkspaceID, OwnerPrincipalID: "other", Visibility: AgentVisibilityPublic, Name: "Public"},
		{AgentID: "private", WorkspaceID: s.WorkspaceID, OwnerPrincipalID: "other", Visibility: AgentVisibilityPrivate, Name: "Private"},
		{AgentID: "foreign", WorkspaceID: "elsewhere", OwnerPrincipalID: "user-1", Visibility: AgentVisibilityPublic, Name: "Foreign"},
		{AgentID: "fallback", OwnerPrincipalID: "user-1", Visibility: AgentVisibilityPrivate, Name: "Fallback"},
	}...)
	states := []AgentAssignmentState{AgentAssignmentStateQueued, AgentAssignmentStateRunning, AgentAssignmentStateStopping, AgentAssignmentStateStopped, AgentAssignmentStateCompleted}
	for i, a := range append(append([]AgentClientRecord{}, s.Agents...), AgentClientRecord{AgentID: "deleted"}) {
		for j, state := range states {
			taskID := fmt.Sprintf("task-%d-%d", i, j)
			thread := AIAgentTaskThreadRecord{TaskID: taskID, ThreadID: taskID, AgentID: a.AgentID, AssignmentID: "assignment", AssignmentState: state, StartedAt: now}
			if a.AgentID == "deleted" {
				thread.AgentSnapshot = &AIAgentTaskThreadAgentSnapshot{AgentID: a.AgentID, WorkspaceID: s.WorkspaceID, OwnerPrincipalID: "user-1", Visibility: AgentVisibilityPrivate, Name: "Retained", CapturedAt: now}
			}
			if j == 0 {
				thread.StartedAt = now.Add(-25 * time.Hour)
			}
			s.TaskThreads[taskID] = []AIAgentTaskThreadRecord{thread}
		}
	}
	if mode != "legacy" {
		s.TaskAgentMemberships = map[string]map[string]AIAgentTaskMembership{}
	}
	if mode == "explicit" {
		s.TaskAgentMemberships = legacyTaskAgentMemberships(s.TaskThreads)
		for taskID, members := range s.TaskAgentMemberships {
			for id, m := range members {
				m.DurableGeneration = "newer-assignment@generation"
				if taskID == "task-0-1" {
					m.DurableGeneration = "assignment@generation"
				}
				if taskID == "task-0-2" {
					removed := now
					m.RemovedAt = &removed
				}
				if taskID == "task-0-4" {
					m.IntentGateAssignmentID = "assignment"
				}
				members[id] = m
			}
		}
	}
	s.TaskThreadMessages = map[string][]AIAgentTaskThreadHistoryMessage{"unrelated": {{MessageID: "message", Body: "unrelated history"}}}
	return s
}
