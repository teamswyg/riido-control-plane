package riidoaiserver

import assignmentcontract "github.com/teamswyg/riido-contracts/assignment"

func (s *DevelopmentAIAgentClientStore) recordAssignmentStatusEventLocked(
	input assignmentEventInput,
	agent AgentClientRecord,
	hadThread bool,
	previousThread AIAgentTaskThreadRecord,
	thread AIAgentTaskThreadRecord,
) {
	waitingForConfirmation := input.State == AssignmentRunning && input.Event.ConfirmationReason.Valid()
	message := assignmentEventVisibleThreadMessage(input.State, input.Type, input.Message, previousThread.Message)
	if waitingForConfirmation {
		// Background events carry the pending reason, but their text is not a question.
		message = previousThread.Message
	}
	if (assignmentMetadataNeedsInput(input.Metadata) ||
		(waitingForConfirmation && input.Type == assignmentcontract.EventAssignmentWaitingForUser)) && input.Message != "" {
		message = input.Message
	}
	response := assignmentEventActionResponse(thread, input.State, message, input.Metadata)

	if waitingForConfirmation {
		response.WorkStatus = AgentWorkStatusWaitingForUser
		response.ConfirmationReason = string(input.Event.ConfirmationReason)
	}
	response.AssignmentID = input.AssignmentID
	s.upsertTaskThreadFromActionLocked(response, "")
	shouldFanoutStatus := shouldFanoutAgentTaskActionEvent(hadThread, previousThread, response)
	agent = applyAssignmentStatusToAgent(agent, response)
	s.agents[input.AgentID] = agent
	if shouldFanoutStatus {
		s.appendAgentTaskActionEvent(response)
	}
	s.appendTaskNotificationLocked(input.Event, response)
}
