package riidoaiserver

import (
	"bytes"
	"log"
	"strings"
	"testing"
	"time"
)

func (s *PersistentAIAgentClientStore) holdOperationForTest(duration time.Duration) {
	s.operationMu.Lock()
	defer s.operationMu.Unlock()
	s.operationMu.acquiredAt = time.Now().Add(-duration)
}

func TestAIAgentOperationHoldLogsSlowOwner(t *testing.T) {
	var output bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(previous) })
	store := &PersistentAIAgentClientStore{}
	store.holdOperationForTest(0)
	if strings.Contains(output.String(), "ai_agent_snapshot_operation_hold") {
		t.Fatal("fast hold was logged")
	}
	store.holdOperationForTest(time.Second)
	if !strings.Contains(output.String(), "ai_agent_snapshot_operation_hold operation=holdOperationForTest hold_ms=") {
		t.Fatalf("slow hold missing bounded operation name or duration: %s", output.String())
	}
}
