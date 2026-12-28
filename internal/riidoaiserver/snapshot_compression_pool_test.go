package riidoaiserver

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"strings"
	"testing"
)

func freshSnapshotGzip(t *testing.T, raw []byte) string {
	t.Helper()
	var out bytes.Buffer
	writer := gzip.NewWriter(&out)
	if _, err := writer.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(out.Bytes())
}

func TestSnapshotCompressionPreservesCanonicalBytesAndOwnership(t *testing.T) {
	for _, value := range []string{"", "fictional-record", strings.Repeat("alpha-row\n", 16384), "different-record", strings.Repeat("beta", 128)} {
		raw := []byte(value)
		got, err := gzipBase64(raw)
		if err != nil || got != freshSnapshotGzip(t, raw) {
			t.Fatal("canonical compressed bytes changed", err)
		}
		decoded, err := gunzipBase64(got)
		if err != nil || !bytes.Equal(decoded, raw) {
			t.Fatal("round trip changed", err)
		}
		if len(raw) > 0 {
			raw[0] = '!'
		}
		if string(decoded) != value {
			t.Fatal("decoded output aliases the input")
		}
	}
}

func TestSnapshotCompressionRecoversAfterInvalidInput(t *testing.T) {
	good, err := gzipBase64([]byte("fictional-clean-record"))
	if err != nil {
		t.Fatal(err)
	}
	compressed, _ := base64.StdEncoding.DecodeString(good)
	corrupt := bytes.Clone(compressed)
	corrupt[len(corrupt)-8] ^= 1
	for _, bad := range []string{"not-base64", base64.StdEncoding.EncodeToString([]byte("not-gzip")), base64.StdEncoding.EncodeToString(compressed[:len(compressed)-5]), base64.StdEncoding.EncodeToString(corrupt)} {
		if _, err := gunzipBase64(bad); err == nil {
			t.Fatal("invalid compressed input accepted")
		}
		decoded, err := gunzipBase64(good)
		if err != nil || string(decoded) != "fictional-clean-record" {
			t.Fatal("invalid input poisoned reuse", err)
		}
	}
}
