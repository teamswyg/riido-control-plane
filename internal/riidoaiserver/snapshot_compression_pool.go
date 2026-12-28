package riidoaiserver

import (
	"bytes"
	"compress/gzip"
	"io"
)

// Bound retained compressor scratch independently of request concurrency. A
// borrower exclusively owns its codec; outputs remain owned by the caller.
var (
	snapshotGzipWriters = make(chan *gzip.Writer, 4)
	snapshotGzipReaders = make(chan *snapshotGzipReader, 4)
)

type snapshotGzipReader struct {
	input  bytes.Reader
	reader *gzip.Reader
}

func borrowSnapshotGzipWriter(out io.Writer) *gzip.Writer {
	select {
	case writer := <-snapshotGzipWriters:
		writer.Reset(out)
		return writer
	default:
		return gzip.NewWriter(out)
	}
}

func returnSnapshotGzipWriter(writer *gzip.Writer) {
	// Do not retain the output buffer, including a large snapshot payload.
	writer.Reset(io.Discard)
	select {
	case snapshotGzipWriters <- writer:
	default:
	}
}

func borrowSnapshotGzipReader(raw []byte) (*snapshotGzipReader, error) {
	var codec *snapshotGzipReader
	select {
	case codec = <-snapshotGzipReaders:
	default:
		codec = &snapshotGzipReader{}
	}
	codec.input.Reset(raw)
	var err error
	if codec.reader == nil {
		codec.reader, err = gzip.NewReader(&codec.input)
	} else {
		err = codec.reader.Reset(&codec.input)
	}
	if err != nil {
		codec.input.Reset(nil)
		return nil, err
	}
	return codec, nil
}

func returnSnapshotGzipReader(codec *snapshotGzipReader) {
	_ = codec.reader.Close()
	codec.reader.Header = gzip.Header{}
	// Both gzip and flate retain this stable reader, not a payload-sized slice.
	codec.input.Reset(nil)
	select {
	case snapshotGzipReaders <- codec:
	default:
	}
}
