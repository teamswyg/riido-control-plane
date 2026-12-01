package riidoaiserver

import (
	"log/slog"
	"runtime"
	"strings"
	"time"
)

const slowAIAgentOperationHold = 500 * time.Millisecond

func logSlowAIAgentOperationHold(heldFor time.Duration) {
	var frames [1]uintptr
	runtime.Callers(3, frames[:])
	frame, _ := runtime.CallersFrames(frames[:]).Next()
	operation := "unknown"
	if _, name, ok := strings.Cut(frame.Function, ".(*PersistentAIAgentClientStore)."); ok {
		operation, _, _ = strings.Cut(name, ".")
	}
	slog.Info("ai_agent_snapshot_operation_hold", "operation", operation, "hold_ms", heldFor.Milliseconds())
}
