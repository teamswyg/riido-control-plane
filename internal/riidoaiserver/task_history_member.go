package riidoaiserver

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"sync"
)

// Each JSON entry is an independent gzip member. Align the member to three
// bytes so concatenating base64 chunks also works for existing readers.
// A gzip comment adds its bytes plus a terminating zero, without changing JSON.
var historyWriters = sync.Pool{New: func() any { return gzip.NewWriter(nil) }}

func historyMember(raw []byte) (string, error) {
	w := historyWriters.Get().(*gzip.Writer)
	defer historyWriters.Put(w)
	var buf bytes.Buffer
	for _, comment := range []string{"", "x", "xxx"} {
		buf.Reset()
		w.Reset(&buf)
		w.Comment = comment
		if _, err := w.Write(raw); err != nil {
			return "", err
		}
		if err := w.Close(); err != nil {
			return "", err
		}
		if buf.Len()%3 == 0 {
			break
		}
	}
	w.Reset(nil)
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
