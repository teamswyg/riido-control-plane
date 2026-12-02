package riidoaiserver

import "encoding/json"

// Records and outbound events are restored from server-owned snapshots. The
// ingress AgentThreadProgressLine decoder deliberately ignores display_message.
func (thread *AIAgentTaskThreadRecord) UnmarshalJSON(raw []byte) error {
	type record AIAgentTaskThreadRecord
	if thread == nil {
		return json.Unmarshal(raw, (*record)(thread))
	}
	wire := struct {
		*record
		Lines restoredTaskProgressLines `json:"lines"`
	}{record: (*record)(thread)}
	if err := json.Unmarshal(raw, &wire); err != nil {
		return decodeSavedProgressDisplayOriginal(raw, (*record)(thread), &thread.Lines)
	}
	if wire.Lines.present {
		thread.Lines = wire.Lines.values()
	}
	return nil
}

func (event *AgentThreadProgressEvent) UnmarshalJSON(raw []byte) error {
	type progressEvent AgentThreadProgressEvent
	if event == nil {
		return json.Unmarshal(raw, (*progressEvent)(event))
	}
	return decodeSavedProgressDisplayOriginal(raw, (*progressEvent)(event), &event.Lines)
}
