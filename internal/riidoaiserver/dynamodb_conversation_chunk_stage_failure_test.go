package riidoaiserver

import (
	"context"
	"testing"
)

func TestChunkStageFailureDoesNotPublishManifest(t *testing.T) {
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
	defer f.close()
	f.failConversationChunk = true
	if err := f.store.SaveAIAgentClientSnapshot(context.Background(), conversationSnapshotForTest(200)); err == nil {
		t.Fatal("chunk failure accepted")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.items[dynamoDBAIAgentClientSnapshotSK]; ok {
		t.Fatal("manifest published despite failed chunk")
	}
}
