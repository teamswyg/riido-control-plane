package riidoaiserver

func runSources(t AIAgentTaskThreadHistoryRecord) map[string]string {
	m := map[string]string{}
	for _, s := range t.Messages {
		if s.MessageID != "" && (s.Body != "" || s.ResultMessage != "" || s.DisplayMessage != "") {
			m[s.MessageID] = externalSessionDigest(string(s.Role), s.Body, s.ResultMessage, s.DisplayMessage)
		}
	}
	return m
}

func (v runRecord) view(t AIAgentTaskThreadHistoryRecord) runView {
	out := runView{RunID: t.RunID, Version: v.Version, Entries: []sourcedEntry{}, Stale: []string{}, Steps: []runStep{}}
	live := runSources(t)
	seen := map[string]bool{}
	for _, e := range v.Entries {
		if e.Stamp != "" && live[e.SourceID] == e.Stamp {
			out.Entries = append(out.Entries, e)
			continue
		}
		if !seen[e.SourceID] {
			out.Stale = append(out.Stale, e.SourceID)
			seen[e.SourceID] = true
		}
	}
	for _, step := range v.Steps {
		if step.RunID == t.RunID {
			out.Steps = append(out.Steps, step)
		}
	}
	return out
}
