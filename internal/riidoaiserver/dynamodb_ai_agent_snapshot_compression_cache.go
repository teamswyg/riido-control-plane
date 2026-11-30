package riidoaiserver

import "slices"

const snapshotCompressionCacheMaxBytes = 8 << 20

// The snapshot command loop owns this cache. It stores only computed gzip;
// hashes, membership fences and database write decisions remain authoritative.
type snapshotPartCompressionCache struct {
	parts map[string]dynamoDBAIAgentClientSnapshotPart
	bytes int
}

func (c *snapshotPartCompressionCache) lookup(name, hash string) (dynamoDBAIAgentClientSnapshotPart, bool) {
	if c == nil {
		return dynamoDBAIAgentClientSnapshotPart{}, false
	}
	part, ok := c.parts[name]
	return part, ok && part.hash == hash
}

func (c *snapshotPartCompressionCache) remember(part dynamoDBAIAgentClientSnapshotPart) {
	if c == nil {
		return
	}
	if old, ok := c.parts[part.name]; ok {
		c.bytes -= len(old.gzip)
		delete(c.parts, part.name)
	}
	if len(part.gzip) > snapshotCompressionCacheMaxBytes || !slices.Contains(dynamoDBAIAgentClientSnapshotPartNames, part.name) {
		return
	}
	if c.bytes+len(part.gzip) > snapshotCompressionCacheMaxBytes {
		clear(c.parts)
		c.bytes = 0
	}
	if c.parts == nil {
		c.parts = make(map[string]dynamoDBAIAgentClientSnapshotPart)
	}
	c.parts[part.name] = part
	c.bytes += len(part.gzip)
}
