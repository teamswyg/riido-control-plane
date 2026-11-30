package riidoaiserver

import (
	"strings"
	"testing"
)

func TestSnapshotCompressionCacheBoundsPayloadAndPartNames(t *testing.T) {
	var cache snapshotPartCompressionCache
	half := strings.Repeat("x", snapshotCompressionCacheMaxBytes/2)
	names := []string{dynamoDBAIAgentClientSnapshotPartAgents, dynamoDBAIAgentClientSnapshotPartDevices, dynamoDBAIAgentClientSnapshotPartDaemons}
	for _, name := range names {
		cache.remember(dynamoDBAIAgentClientSnapshotPart{name: name, gzip: half, hash: "first"})
		if cache.bytes > snapshotCompressionCacheMaxBytes {
			t.Fatal("cache exceeded its byte bound")
		}
	}
	if cache.bytes != len(half) || len(cache.parts) != 1 {
		t.Fatal("cache did not evict when the budget was exhausted")
	}
	cache.remember(dynamoDBAIAgentClientSnapshotPart{name: names[2], gzip: "small", hash: "next"})
	if _, ok := cache.lookup(names[2], "first"); ok {
		t.Fatal("old hash remained current")
	}
	if part, ok := cache.lookup(names[2], "next"); !ok || part.gzip != "small" {
		t.Fatal("replacement encoding unavailable")
	}
	cache.remember(dynamoDBAIAgentClientSnapshotPart{name: "unknown", gzip: "x", hash: "other"})
	if _, ok := cache.lookup("unknown", "other"); ok {
		t.Fatal("unbounded part name entered cache")
	}
	huge := strings.Repeat("x", snapshotCompressionCacheMaxBytes+1)
	cache.remember(dynamoDBAIAgentClientSnapshotPart{name: names[2], gzip: huge, hash: "huge"})
	if _, ok := cache.lookup(names[2], "huge"); ok || cache.bytes != 0 {
		t.Fatal("oversized encoding was retained")
	}
}
