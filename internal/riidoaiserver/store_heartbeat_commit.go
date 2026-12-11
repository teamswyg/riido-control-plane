package riidoaiserver

func (s *Store) commitHeartbeatCommand(state *storeState, msg heartbeatCmd) {
	response, mutations, err := s.handleHeartbeat(msg.ctx, state, msg.agentID, msg.req)
	if err == nil && len(mutations) > 0 {
		for _, mutation := range mutations {
			if mutation.operationAlreadySaved {
				continue
			}
			err = s.saveOperation(state, mutation.operationType, mutation.assignment, mutation.events)
			if err != nil {
				break
			}
		}
		if err == nil {
			err = s.saveSnapshot(state)
		}
	}
	msg.reply <- heartbeatResult{response: response, mutations: mutations, err: err}
}
