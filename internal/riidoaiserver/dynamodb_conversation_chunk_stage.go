package riidoaiserver

import "context"

func (s *DynamoDBAIAgentClientSnapshot) stageConversationChunks(ctx context.Context, items []map[string]map[string]string, credentials AWSCredentials) ([]map[string]map[string]string, error) {
	writes := make([]map[string]map[string]string, 0, len(items))
	seen := map[string]bool{}
	chunks := []map[string]map[string]string{}
	for _, item := range items {
		if dynamoDBStringValue(item, "pk") != conversationChunkPK {
			writes = append(writes, item)
			continue
		}
		hash := dynamoDBStringValue(item, "sk")
		if !seen[hash] && !s.history.known(hash) {
			chunks = append(chunks, item)
			seen[hash] = true
		}
	}
	if err := s.putConversationChunks(ctx, chunks, credentials); err != nil {
		return nil, err
	}
	return writes, nil
}
