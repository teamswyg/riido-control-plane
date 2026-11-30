package riidoaiserver

import "testing"

func BenchmarkSnapshotCompressionEncoding(b *testing.B) {
	snapshot := conversationSnapshotForTest(2000)
	_, previous, _, err := encodeSplitDynamoDBAIAgentClientSnapshot(snapshot, nil)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("uncached_unchanged", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, _, _, err := encodeSplitDynamoDBAIAgentClientSnapshot(snapshot, previous); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("cached_unchanged", func(b *testing.B) {
		store := &DynamoDBAIAgentClientSnapshot{}
		if _, _, _, err := store.encodeSnapshot(snapshot, previous); err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		for b.Loop() {
			if _, _, _, err := store.encodeSnapshot(snapshot, previous); err != nil {
				b.Fatal(err)
			}
		}
	})
}
