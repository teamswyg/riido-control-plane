package riidoaiserver

import (
	"strings"
	"time"
)

func workspaceProfilesRepairSnapshot(now time.Time) AIAgentClientSnapshot {
	snapshot := snapshotTestRecord(now)
	snapshot.Version, snapshot.ExpectedVersion = 2, 1
	snapshot.Agents = append(snapshot.Agents, AgentClientRecord{
		AgentID: "private-agent", WorkspaceID: snapshot.WorkspaceID, OwnerPrincipalID: "other", Visibility: AgentVisibilityPrivate,
	})
	snapshot.TaskThreads["task"] = []AIAgentTaskThreadRecord{{
		TaskID: "task", ThreadID: "thread", AgentID: "agent-a", AssignmentID: "assignment",
		AssignmentState: AgentAssignmentStateRunning, WorkStatus: AgentWorkStatusRunning, StartedAt: now,
	}}
	snapshot.TaskThreads["private-task"] = []AIAgentTaskThreadRecord{{
		TaskID: "private-task", ThreadID: "private-thread", AgentID: "private-agent", AssignmentID: "private-assignment",
		AssignmentState: AgentAssignmentStateRunning, WorkStatus: AgentWorkStatusRunning, StartedAt: now,
	}}
	snapshot.TaskThreadMessages = map[string][]AIAgentTaskThreadHistoryMessage{
		"private-thread": {
			{MessageID: "private-message", Role: AIAgentTaskThreadMessageRoleUser, Body: "fixture message", Seq: 1},
		},
	}
	snapshot.DeviceCredentials = []AIAgentClientDeviceCredentialSnapshot{{
		DeviceID: "device-a", OwnerPrincipalID: "user-1", WorkspaceID: snapshot.WorkspaceID,
		SecretHashSHA256: strings.Repeat("a", 64), IssuedAt: now,
	}}
	snapshot.TaskAgentMemberships = map[string]map[string]AIAgentTaskMembership{
		"task": {
			"agent-a": {AgentID: "agent-a", AssignedAt: now, DurableGeneration: "membership-generation"},
		},
	}
	return snapshot
}
