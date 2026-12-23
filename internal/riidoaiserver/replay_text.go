package riidoaiserver

// Each event can repeat the full prompt and instructions. Share only equal,
// immutable strings within this load. The index survives slice reallocations.
func shareReplayText(records []AssignmentOperationRecord, last map[string]int, a *Assignment) {
	if i, ok := last[a.ID]; ok {
		prior := &records[i].Assignment
		if a.Prompt == prior.Prompt {
			a.Prompt = prior.Prompt
		}
		if a.AgentInstruction == prior.AgentInstruction {
			a.AgentInstruction = prior.AgentInstruction
		}
	}
	last[a.ID] = len(records)
}
