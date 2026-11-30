package riidoaiserver

func encodeDynamoDBAIAgentClientSnapshotParts(snapshot AIAgentClientSnapshot, cache *snapshotPartCompressionCache) ([]dynamoDBAIAgentClientSnapshotPart, error) {
	values := []struct {
		name  string
		value any
	}{
		{name: dynamoDBAIAgentClientSnapshotPartDevices, value: snapshot.Devices},
		{name: dynamoDBAIAgentClientSnapshotPartDeviceCredentials, value: snapshot.DeviceCredentials},
		{name: dynamoDBAIAgentClientSnapshotPartDeviceConnections, value: snapshot.DeviceConnectionGrants},
		{name: dynamoDBAIAgentClientSnapshotPartDaemons, value: snapshot.Daemons},
		{name: dynamoDBAIAgentClientSnapshotPartAgents, value: snapshot.Agents},
		{name: dynamoDBAIAgentClientSnapshotPartFixtures, value: snapshot.Fixtures},
		{name: dynamoDBAIAgentClientSnapshotPartTaskRequestReceipts, value: snapshot.TaskRequestReceipts},
		{name: dynamoDBAIAgentClientSnapshotPartTaskThreads, value: snapshot.TaskThreads},
		{name: dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships, value: snapshot.TaskAgentMemberships},
		{name: dynamoDBAIAgentClientSnapshotPartTaskThreadMessages, value: snapshot.TaskThreadMessages},
		{name: dynamoDBAIAgentClientSnapshotPartEvents, value: snapshot.Events},
		{name: dynamoDBAIAgentClientSnapshotPartOnboardingAgentCreates, value: snapshot.OnboardingAgentCreates},
		{name: dynamoDBAIAgentClientSnapshotPartOnboardingCreated, value: snapshot.OnboardingCreatedIDs},
		{name: dynamoDBAIAgentClientSnapshotPartOnboardingDone, value: snapshot.OnboardingCompletions},
		{name: dynamoDBAIAgentClientSnapshotPartOnboardingThreads, value: snapshot.OnboardingCompletionThreads},
	}
	parts := make([]dynamoDBAIAgentClientSnapshotPart, 0, len(values))
	for _, value := range values {
		part, err := encodeDynamoDBAIAgentClientSnapshotPartCached(value.name, value.value, cache)
		if err != nil {
			return nil, err
		}
		parts = append(parts, part)
	}
	return parts, nil
}
