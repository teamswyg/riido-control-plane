package riidoaiserver

import (
	"encoding/json"
	"fmt"
)

func snapshotEvents(events []ClientStreamEvent) ([]AIAgentClientEventSnapshot, error) {
	out := make([]AIAgentClientEventSnapshot, 0, len(events))
	for _, event := range events {
		payload, err := json.Marshal(event.Payload)
		if err != nil {
			return nil, fmt.Errorf("snapshot ai agent client event %s: %w", event.EventType, err)
		}
		out = append(out, AIAgentClientEventSnapshot{
			Seq:       event.Seq,
			EventType: event.EventType,
			Payload:   payload,
		})
	}
	return out, nil
}

func restoreSnapshotEvents(events []AIAgentClientEventSnapshot) ([]ClientStreamEvent, error) {
	out := make([]ClientStreamEvent, 0, len(events))
	for _, event := range events {
		payload, err := restoreSnapshotEventPayload(event.EventType, event.Payload)
		if err != nil {
			return nil, fmt.Errorf("restore ai agent client event %s: %w", event.EventType, err)
		}
		out = append(out, ClientStreamEvent{
			Seq:       event.Seq,
			EventType: event.EventType,
			Payload:   payload,
		})
	}
	return out, nil
}

func restoreSnapshotEventPayload(eventType string, raw json.RawMessage) (any, error) {
	switch eventType {
	case AgentClientEventDeviceRuntimeSnapshot:
		var payload DeviceRuntimeSnapshotEvent
		return payload, json.Unmarshal(raw, &payload)
	case AgentClientEventDeviceDaemonStatus:
		var payload DeviceDaemonStatusEvent
		return payload, json.Unmarshal(raw, &payload)
	case AgentClientEventEditabilityChanged:
		var payload AgentEditabilityChangedEvent
		return payload, json.Unmarshal(raw, &payload)
	case AgentClientEventTaskNotification:
		var payload AgentTaskNotificationEvent
		return payload, json.Unmarshal(raw, &payload)
	case AgentClientEventWorkStatusChanged:
		var payload AgentWorkStatusChangedEvent
		return payload, json.Unmarshal(raw, &payload)
	case AgentClientEventThreadProgress:
		var payload AgentThreadProgressEvent
		return payload, json.Unmarshal(raw, &payload)
	case AgentClientEventContextRead:
		var payload AgentContextReadEvent
		return payload, json.Unmarshal(raw, &payload)
	default:
		var payload map[string]any
		return payload, json.Unmarshal(raw, &payload)
	}
}
