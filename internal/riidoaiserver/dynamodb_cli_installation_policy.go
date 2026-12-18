package riidoaiserver

import "context"

func (s *DynamoDBAssignmentOperationStore) readCLIInstallationPolicy(ctx context.Context, id cliInstallationIdentity, owners cliInstallationDeviceOwnerReader) (cliInstallationPolicy, error) {
	for range 3 {
		if err := ctx.Err(); err != nil {
			return cliInstallationPolicy{}, err
		}
		link, item, err := s.loadCLIInstallationLink(ctx, id)
		if err != nil {
			return cliInstallationPolicy{}, err
		}
		set := cliInstallationReadSet{link: link, found: len(item) > 0, observation: deviceExecutionUnknown}
		actions := []dynamoDBTransactWriteItem{{ConditionCheck: s.installationItemCondition(item, cliInstallationLinkKey(id))}}
		owner := ""
		if set.found {
			key := devicePolicyKey(link.DeviceID)
			revision, err := s.executionTerminationGet(ctx, key["pk"]["S"], key["sk"]["S"])
			if err != nil {
				return cliInstallationPolicy{}, err
			}
			set.revision, err = devicePolicyRevision(revision, link.DeviceID)
			if err != nil || set.revision == 0 {
				return cliInstallationPolicy{}, errCLIInstallationUnavailable
			}
			view, err := cliPolicyDeviceView(ctx, owners)
			if err != nil {
				return cliInstallationPolicy{}, err
			}
			if dynamoDBStringValue(revision, "policy_schema") == executionCoverageSchema {
				coverage, err := executionCoverageFromItem(revision, link.DeviceID)
				if err != nil {
					return cliInstallationPolicy{}, err
				}
				set.coverage = &coverage
				set.coverageAuthority, err = currentCLIInstallationCoverage(ctx, view, coverage)
				if err != nil {
					return cliInstallationPolicy{}, err
				}
			}
			owner, err = view.cliInstallationDeviceOwner(ctx, link.DeviceID)
			if err != nil {
				return cliInstallationPolicy{}, err
			}
			if set.coverage == nil || set.coverage.Unresolved > 0 {
				set.observation, err = s.installationExecutionObservation(ctx, link.DeviceID)
				if err != nil {
					return cliInstallationPolicy{}, err
				}
			}
			if set.coverage != nil {
				actions = append(actions, dynamoDBTransactWriteItem{ConditionCheck: executionCoverageCondition(s.tableName, *set.coverage)})
			} else {
				actions = append(actions, s.devicePolicyFence(link.DeviceID, set.revision))
			}
		}
		_, err = s.assignmentContextRequest(ctx, dynamoDBTransactWriteTarget, struct{ TransactItems []dynamoDBTransactWriteItem }{actions})
		if err == nil {
			return installationPolicyFromRead(set, owner, s.now()), nil
		}
	}
	return cliInstallationPolicy{}, errCLIInstallationUnavailable
}
