package riidoaiserver

import "strings"

// emptyCommentThreadLinksPartHash is the hash of the part written for no links.
// A replica that predates the part omits it, so both forms mean "no links".
var emptyCommentThreadLinksPartHash = sha256Hex([]byte("null"))

// checkOwnedSnapshotPartFence stops even an ordinary heartbeat or event writer
// from replacing conversation parts, or the pending comment thread links, that
// another replica advanced after this writer's last load. The writer reloads
// and its caller retries, so it then sees the other replica's change.
func (s *DynamoDBAIAgentClientSnapshot) checkOwnedSnapshotPartFence(snapshot AIAgentClientSnapshot, current map[string]map[string]string, committed map[string]string) error {
	if snapshotHasConversationHistory(snapshot) || strings.Contains(dynamoDBStringValue(current, "part_hashes_json"), conversationHistoryManifestGuard) {
		for _, part := range []string{dynamoDBAIAgentClientSnapshotPartTaskThreads, dynamoDBAIAgentClientSnapshotPartTaskThreadMessages} {
			if s.partHashes[part] != committed[part] {
				return withFailureStage("owned_save_publication_conflict", errTaskAgentSnapshotChanged)
			}
		}
	}
	part := dynamoDBAIAgentClientSnapshotPartCommentThreadLinks
	if commentThreadLinksPartHash(s.partHashes[part]) != commentThreadLinksPartHash(committed[part]) {
		return withFailureStage("owned_save_thread_link_conflict", errTaskAgentSnapshotChanged)
	}
	return nil
}

func commentThreadLinksPartHash(hash string) string {
	if hash == "" {
		return emptyCommentThreadLinksPartHash
	}
	return hash
}
