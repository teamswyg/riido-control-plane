package riidoaiserver

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"strings"
)

// Ordinary snapshot writers preserve the committed relation. Only a scoped
// publication/removal may apply its one task/Agent delta to the fresh map.
func (s *DynamoDBAIAgentClientSnapshot) saveMembershipOwnedSnapshot(ctx context.Context, requested AIAgentClientSnapshot, credentials AWSCredentials) (dynamoDBAIAgentClientSnapshotWriteStats, int64, error) {
	mutation, scoped := taskAgentSnapshotMutation(ctx)
	createMutation, _ := ctx.Value(onboardingAgentCreateMutationContextKey{}).(bool)
	for attempt := 0; attempt < 3; attempt++ {
		history := s.writerHistory()
		committed, err := s.readMembershipCommit(context.WithValue(ctx, taskReadKey{}, history), nil, credentials)
		if err != nil {
			return dynamoDBAIAgentClientSnapshotWriteStats{}, 0, withFailureStage("owned_save_read", err)
		}
		current := dynamoDBAIAgentClientSnapshotCurrentItem(committed)
		oldMember := dynamoDBAIAgentClientSnapshotItemsByPart(committed)[dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships]
		if (scoped || createMutation) && current != nil {
			var committedHashes map[string]string
			if err := decodeConversationManifestHashes([]byte(dynamoDBStringValue(current, "part_hashes_json")), &committedHashes); err != nil {
				return dynamoDBAIAgentClientSnapshotWriteStats{}, 0, err
			}
			if createMutation && !maps.Equal(s.partHashes, committedHashes) {
				return dynamoDBAIAgentClientSnapshotWriteStats{}, 0, withFailureStage("owned_save_precheck", errTaskAgentSnapshotChanged)
			}
			for part, hash := range s.partHashes {
				if committedHashes[part] != hash {
					return dynamoDBAIAgentClientSnapshotWriteStats{}, 0, withFailureStage("owned_save_precheck_generation", errTaskAgentSnapshotChanged)
				}
			}
		}
		snapshot := requested
		if current != nil {
			var relation AIAgentClientSnapshot
			if err := decodeCommittedTaskAgentMemberships(current, oldMember, &relation); err != nil {
				return dynamoDBAIAgentClientSnapshotWriteStats{}, 0, err
			}
			if relation.TaskAgentMemberships != nil {
				if scoped {
					baseline := relation.TaskAgentMemberships[mutation.scope.taskID][mutation.scope.agentID]
					if !sameTaskAgentMembershipBaseline(baseline, mutation.baseline) {
						return dynamoDBAIAgentClientSnapshotWriteStats{}, 0, withFailureStage("owned_save_membership_fence", ErrAIAgentMembershipChanged)
					}
					delta := requested.TaskAgentMemberships[mutation.scope.taskID][mutation.scope.agentID]
					snapshot.TaskAgentMemberships = copyTaskAgentMemberships(relation.TaskAgentMemberships)
					if snapshot.TaskAgentMemberships[mutation.scope.taskID] == nil {
						snapshot.TaskAgentMemberships[mutation.scope.taskID] = map[string]AIAgentTaskMembership{}
					}
					snapshot.TaskAgentMemberships[mutation.scope.taskID][mutation.scope.agentID] = delta
				} else {
					snapshot.TaskAgentMemberships = relation.TaskAgentMemberships
				}
			}
		}
		if current != nil {
			if err := mergeCommittedEnrollmentState(ctx, committed, &snapshot); err != nil {
				return dynamoDBAIAgentClientSnapshotWriteStats{}, 0, withFailureStage("owned_save_enrollment", err)
			}
			if err := mergeCommittedDeviceConnectionGrants(committed, &snapshot); err != nil {
				return dynamoDBAIAgentClientSnapshotWriteStats{}, 0, withFailureStage("owned_save_connection", err)
			}
			if err := s.mergeCommittedOnboardingSnapshot(committed, &snapshot, history); err != nil {
				return dynamoDBAIAgentClientSnapshotWriteStats{}, 0, withFailureStage("owned_save_onboarding", err)
			}
		}
		var committedHashes map[string]string
		if current != nil {
			if err := decodeConversationManifestHashes([]byte(dynamoDBStringValue(current, "part_hashes_json")), &committedHashes); err != nil {
				return dynamoDBAIAgentClientSnapshotWriteStats{}, 0, err
			}
			// Even an ordinary heartbeat/event writer must not replace conversation
			// parts that another replica advanced after this writer's last load.
			if snapshotHasConversationHistory(snapshot) || strings.Contains(dynamoDBStringValue(current, "part_hashes_json"), conversationHistoryManifestGuard) {
				for _, part := range []string{dynamoDBAIAgentClientSnapshotPartTaskThreads, dynamoDBAIAgentClientSnapshotPartTaskThreadMessages} {
					if s.partHashes[part] != committedHashes[part] {
						return dynamoDBAIAgentClientSnapshotWriteStats{}, 0, withFailureStage("owned_save_publication_conflict", errTaskAgentSnapshotChanged)
					}
				}
			}
		}
		items, hashes, encoded, err := encodeSplitDynamoDBAIAgentClientSnapshot(snapshot, committedHashes)
		if err != nil {
			return dynamoDBAIAgentClientSnapshotWriteStats{}, 0, withFailureStage("owned_save_encode", err)
		}
		stats := dynamoDBAIAgentClientSnapshotWritePressure(items)
		writes, err := s.stageConversationChunks(ctx, items, credentials)
		if err != nil {
			return stats, encoded, withFailureStage("owned_save_chunks", err)
		}

		actions, err := s.enrollmentSecurityActions(ctx, snapshot, credentials)
		if err != nil {
			return stats, encoded, err
		}
		if scoped {
			condition := "attribute_not_exists(pk) AND attribute_not_exists(sk)"
			var values map[string]map[string]string
			if mutation.scope.generation != "" {
				condition = "generation = :generation"
				values = map[string]map[string]string{":generation": {"S": mutation.scope.generation}}
			}
			actions = append(actions, dynamoDBTransactWriteItem{ConditionCheck: &dynamoDBTransactWriteConditionCheckAction{TableName: s.tableName, Key: taskAgentDynamoKey(mutation.scope.taskID, mutation.scope.agentID, taskAgentGenerationSK), ConditionExpression: condition, ExpressionAttributeValues: values}})
		}
		for _, item := range writes {
			put := &dynamoDBTransactWritePutAction{TableName: s.tableName, Item: item}
			if dynamoDBStringValue(item, "sk") == dynamoDBAIAgentClientSnapshotSK {
				if current == nil {
					put.ConditionExpression = "attribute_not_exists(pk) AND attribute_not_exists(sk)"
				} else {
					put.ConditionExpression = "part_hashes_json = :snapshot_hashes"
					put.ExpressionAttributeValues = map[string]map[string]string{":snapshot_hashes": {"S": dynamoDBStringValue(current, "part_hashes_json")}}
				}
			}
			if dynamoDBAIAgentClientSnapshotPartName(item) == dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships {
				if oldMember == nil {
					put.ConditionExpression = "attribute_not_exists(pk) AND attribute_not_exists(sk)"
				} else {
					put.ConditionExpression = "part_hash = :member_hash"
					put.ExpressionAttributeValues = map[string]map[string]string{":member_hash": {"S": dynamoDBStringValue(oldMember, "part_hash")}}
				}
			}
			actions = append(actions, dynamoDBTransactWriteItem{Put: put})
		}
		if scoped {
			receipt, err := s.publicationReceiptAction(ctx, mutation, credentials)
			if err != nil {
				return stats, encoded, err
			}
			if receipt != nil {
				actions = append(actions, *receipt)
			}
		}
		payload, err := json.Marshal(struct{ TransactItems []dynamoDBTransactWriteItem }{actions})
		if err != nil {
			return stats, encoded, err
		}
		markSnapshotWriteSent(ctx)
		_, err = doDynamoDBJSON(ctx, dynamoDBRequest{endpoint: s.endpoint, endpointHost: s.endpointHost, region: s.region, target: dynamoDBTransactWriteTarget, payload: payload, credentials: credentials, httpClient: s.httpClient, now: s.now})
		if err == nil {
			s.partHashes = hashes
			// The caller still holds its requested cache; retain that observation as
			// the delta baseline, not values preserved from another replica.
			s.onboardingBaseline = onboardingOwnedSnapshot(requested)
			return stats, encoded, nil
		}
		if !isDynamoDBTransactionContention(err) {
			return stats, encoded, markSentSnapshotWriteFailure(fmt.Errorf("dynamodb commit owned task Agent membership: %w", err))
		}
		if scoped {
			marker, err := s.readTaskAgentGeneration(ctx, mutation.scope, credentials)
			if err != nil {
				return stats, encoded, err
			}
			if marker != mutation.scope.generation {
				return stats, encoded, withFailureStage("owned_save_condition_membership", ErrAIAgentMembershipChanged)
			}
			return stats, encoded, withFailureStage("owned_save_condition_snapshot", errTaskAgentSnapshotChanged)
		}
	}
	return dynamoDBAIAgentClientSnapshotWriteStats{}, 0, withFailureStage("owned_save_retries_exhausted", errTaskAgentSnapshotChanged)
}
