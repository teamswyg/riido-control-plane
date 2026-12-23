package riidoaiserver

func copyClientVisibleProgressLines(lines []AgentThreadProgressLine) []AgentThreadProgressLine {
	out := make([]AgentThreadProgressLine, 0, len(lines))
	for _, line := range lines {
		line.Message = clientVisibleTaskThreadText(line.Message)
		if line.Message == "" || line.Message == clientMessageAgentBusyQueued || line.Message == clientMessageTaskQueued {
			continue
		}
		out = append(out, line)
	}
	return out
}
