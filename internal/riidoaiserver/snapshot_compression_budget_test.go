package riidoaiserver

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestSnapshotCompressionConcurrentPayloadIsolation(t *testing.T) {
	var group sync.WaitGroup
	for id := range 16 {
		group.Go(func() {
			for round := range 8 {
				raw := []byte(strings.Repeat(fmt.Sprintf("fixture-%d-%d/", id, round), 64+id))
				encoded, err := gzipBase64(raw)
				if err != nil {
					t.Error(err)
					return
				}
				decoded, err := gunzipBase64(encoded)
				if err != nil || !bytes.Equal(decoded, raw) {
					t.Error("concurrent payload crossed", err)
					return
				}
			}
		})
	}
	group.Wait()
}

func TestSnapshotCompressionScratchWorkBudget(t *testing.T) {
	raw := []byte(strings.Repeat("fixture-record/", 64))
	if _, err := gzipBase64(raw); err != nil {
		t.Fatal(err)
	}
	result := testing.Benchmark(func(b *testing.B) {
		b.Helper()
		b.ReportAllocs()
		for range b.N {
			encoded, err := gzipBase64(raw)
			if err != nil {
				b.Fatal(err)
			}
			decoded, err := gunzipBase64(encoded)
			if err != nil || !bytes.Equal(decoded, raw) {
				b.Fatal("round trip", err)
			}
		}
	})
	t.Logf("compression round trip: %s %s", result.String(), result.MemString())
	if result.AllocedBytesPerOp() > 64<<10 {
		t.Fatalf("small snapshot recreates large scratch: %d bytes/op", result.AllocedBytesPerOp())
	}
}
