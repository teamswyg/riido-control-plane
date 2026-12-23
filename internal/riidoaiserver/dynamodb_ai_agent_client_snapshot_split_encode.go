package riidoaiserver

import (
	"encoding/json"
	"fmt"
)

func encodeSplitDynamoDBAIAgentClientSnapshot(snapshot AIAgentClientSnapshot, previousHashes map[string]string) ([]map[string]map[string]string, map[string]string, int64, error) {
	return new(taskHistoryCache).encodeSplit(snapshot, previousHashes)
}

func (c *taskHistoryCache) encodeSplit(snapshot AIAgentClientSnapshot, previousHashes map[string]string) ([]map[string]map[string]string, map[string]string, int64, error) {
	parts, err := c.encodeParts(snapshot, previousHashes)
	if err != nil {
		return nil, nil, 0, err
	}
	items := make([]map[string]map[string]string, 0, len(parts)+1)
	hashes := make(map[string]string, len(parts))
	var encodedBytes int64
	for _, part := range parts {
		hashes[part.name] = part.hash
		encodedBytes += int64(len(part.gzip))
		for _, chunk := range part.chunks {
			encodedBytes += int64(len(chunk))
		}
		// Always couple membership to CURRENT, including unchanged membership.
		// A different writer may have replaced the physical part since our load.
		if part.name != dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships && previousHashes != nil && previousHashes[part.name] == part.hash {
			continue
		}
		partItems, err := conversationPartItems(snapshot, part)
		if err != nil {
			return nil, nil, 0, err
		}
		items = append(items, partItems...)
	}
	items = append(items, dynamoDBAIAgentClientSnapshotManifestItem(snapshot, hashes))
	return items, hashes, encodedBytes, nil
}

func (c *taskHistoryCache) encodeParts(snapshot AIAgentClientSnapshot, previousHashes map[string]string) ([]dynamoDBAIAgentClientSnapshotPart, error) {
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
	values = withCommentThreadLinksPart(values, snapshot.PendingCommentThreadLinks)
	parts := make([]dynamoDBAIAgentClientSnapshotPart, 0, len(values))
	for _, value := range values {
		previous := previousHashes[value.name]
		if value.name == dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships {
			previous = ""
		}
		part, err := c.encode(value.name, value.value, previous)
		if err != nil {
			return nil, err
		}
		parts = append(parts, part)
	}
	return parts, nil
}

func encodeDynamoDBAIAgentClientSnapshotPart(name string, value any) (dynamoDBAIAgentClientSnapshotPart, error) {
	return encodeChangedSnapshotPart(name, value, "")
}

// Compute the canonical hash before compression. A committed, unchanged
// part needs only its hash in CURRENT. Membership is always written.
func encodeChangedSnapshotPart(name string, value any, previous string) (dynamoDBAIAgentClientSnapshotPart, error) {
	jsonBytes, err := json.Marshal(value)
	if err != nil {
		return dynamoDBAIAgentClientSnapshotPart{}, fmt.Errorf("encode AI Agent client snapshot part %s: %w", name, err)
	}
	hash := sha256Hex(jsonBytes)
	if hash == previous {
		return dynamoDBAIAgentClientSnapshotPart{name: name, hash: hash}, nil
	}
	gzipped, err := gzipBase64(jsonBytes)
	if err != nil {
		return dynamoDBAIAgentClientSnapshotPart{}, fmt.Errorf("gzip AI Agent client snapshot part %s: %w", name, err)
	}
	return dynamoDBAIAgentClientSnapshotPart{
		name: name,
		gzip: gzipped,
		hash: hash,
	}, nil
}
