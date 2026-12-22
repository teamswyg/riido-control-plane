package riidoaiserver

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
)

var errChunkUploadRejected = errors.New("example chunk upload rejected")

type chunkDrainTransport struct {
	entered     chan struct{}
	failed      chan struct{}
	release     chan struct{}
	releaseOnce sync.Once
	calls       atomic.Int32
	uploaded    atomic.Bool
}

func (f *chunkDrainTransport) unblock() {
	f.releaseOnce.Do(func() { close(f.release) })
}

func (f *chunkDrainTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	defer r.Body.Close()
	switch f.calls.Add(1) {
	case 1:
		select {
		case <-f.entered:
		case <-r.Context().Done():
			return nil, r.Context().Err()
		}
		close(f.failed)
		return nil, errChunkUploadRejected
	case 2:
		close(f.entered)
		select {
		case <-r.Context().Done():
			return nil, r.Context().Err()
		case <-f.release:
		}
		if err := r.Context().Err(); err != nil {
			return nil, err
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		if !json.Valid(body) || int64(len(body)) != r.ContentLength {
			return nil, errors.New("incomplete chunk upload body")
		}
		f.uploaded.Store(true)
	default:
		return nil, errors.New("queued chunk or manifest sent after failure")
	}
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{}`))}, nil
}
