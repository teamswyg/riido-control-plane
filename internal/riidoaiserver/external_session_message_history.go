package riidoaiserver

import (
	"context"
	"encoding/json"
	"sort"
)

// Filter by the authorized thread projection. The append-only message and the
// applied job state were committed together, outside the mutable client snapshot.
func (s *DynamoDBAssignmentOperationStore) addExternalMessages(ctx context.Context, workspace, task string, history AIAgentTaskThreadHistoryCollectionResponse) (AIAgentTaskThreadHistoryCollectionResponse, error) {
	if len(history.Threads) == 0 || workspace == "" {
		return history, nil
	}
	creds, err := s.credentialsProvider.Credentials(ctx)
	if err != nil {
		return AIAgentTaskThreadHistoryCollectionResponse{}, err
	}
	byID := map[string]int{}
	for i, thread := range history.Threads {
		if thread.TaskID == task {
			byID[thread.ThreadID] = i
		}
	}
	var cursor sessionDynamoItem
	copied := map[int]bool{}
	for {
		page, err := s.externalPage(ctx, creds, externalMessagesPK(workspace, task), cursor, 128)
		if err != nil {
			return AIAgentTaskThreadHistoryCollectionResponse{}, err
		}
		for _, item := range page.Items {
			var stored externalSummaryMessage
			if err := json.Unmarshal([]byte(dynamoDBStringValue(item, "payload")), &stored); err != nil {
				return AIAgentTaskThreadHistoryCollectionResponse{}, err
			}
			i, visible := byID[stored.ThreadID]
			if !visible {
				continue
			}
			if !copied[i] {
				history.Threads[i].Messages = append([]AIAgentTaskThreadHistoryMessage(nil), history.Threads[i].Messages...)
				copied[i] = true
			}
			history.Threads[i].Messages = append(history.Threads[i].Messages, stored.Message)
		}
		cursor = page.LastEvaluatedKey
		if len(cursor) == 0 {
			break
		}
	}
	for i := range copied {
		messages := history.Threads[i].Messages
		sort.SliceStable(messages, func(a, b int) bool { return messages[a].ObservedAt.Before(messages[b].ObservedAt) })
	}
	return history, nil
}
