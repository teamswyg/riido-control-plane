package riidoaiserver

import "context"

type commentThreadLinkReaderContextKey struct{}

type clientCacheRestoreContextKey struct{}

// withClientCacheRestore marks a load whose result replaces the client cache.
// Only that load moves the links baseline: a read made only to check other
// state leaves the cache, and so the links it will save, unchanged.
func withClientCacheRestore(ctx context.Context) context.Context {
	return context.WithValue(ctx, clientCacheRestoreContextKey{}, true)
}

func restoresClientCache(ctx context.Context) bool {
	restore, _ := ctx.Value(clientCacheRestoreContextKey{}).(bool)
	return restore
}

// withCommentThreadLinkReader marks a projection that consulted the pending
// links: it must have seen the committed links, so a stale copy reloads.
func withCommentThreadLinkReader(ctx context.Context) context.Context {
	return context.WithValue(ctx, commentThreadLinkReaderContextKey{}, true)
}

// settleCommentThreadLinksWrite decides the links part of an owned save. A
// writer that changed or consulted its links must hold the committed links;
// every other writer keeps the committed part untouched, like the membership
// relation, so a link change elsewhere never rejects an unrelated save.
func (s *DynamoDBAIAgentClientSnapshot) settleCommentThreadLinksWrite(ctx context.Context, snapshot AIAgentClientSnapshot, items []map[string]map[string]string, hashes, committed map[string]string) ([]map[string]map[string]string, bool, error) {
	part := dynamoDBAIAgentClientSnapshotPartCommentThreadLinks
	reader, _ := ctx.Value(commentThreadLinkReaderContextKey{}).(bool)
	if committed == nil {
		return items, true, nil
	}
	if reader || hashes[part] != s.localCommentThreadLinksHash {
		if s.localCommentThreadLinksHash != committed[part] {
			return nil, false, withFailureStage("owned_save_thread_link_conflict", errTaskAgentSnapshotChanged)
		}
		return items, true, nil
	}
	kept := make([]map[string]map[string]string, 0, len(items))
	for _, item := range items {
		if dynamoDBAIAgentClientSnapshotPartName(item) != part && dynamoDBStringValue(item, "sk") != dynamoDBAIAgentClientSnapshotSK {
			kept = append(kept, item)
		}
	}
	if hash, ok := committed[part]; ok {
		hashes[part] = hash
	} else {
		delete(hashes, part)
	}
	return append(kept, dynamoDBAIAgentClientSnapshotManifestItem(snapshot, hashes)), false, nil
}

// observeCommentThreadLinksWrite records the links this replica holds after a
// load or a save that wrote its own links.
func (s *DynamoDBAIAgentClientSnapshot) observeCommentThreadLinksWrite(hashes map[string]string, written bool) {
	if written {
		s.localCommentThreadLinksHash = hashes[dynamoDBAIAgentClientSnapshotPartCommentThreadLinks]
	}
}
