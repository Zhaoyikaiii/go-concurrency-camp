package check

import (
	"errors"
	"io"
)

// WriterFunc lets an exercise specify short writes and their errors.
type WriterFunc func([]byte) (int, error)

func (f WriterFunc) Write(p []byte) (int, error) { return f(p) }

// ErrorReader always fails its next read.
type ErrorReader struct{}

func (ErrorReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

// HalfWriter closes the upload side of an in-memory duplex connection.
type HalfWriter struct{ *io.PipeWriter }

func (w HalfWriter) CloseWrite() error { return w.Close() }

// ReadCloser reports when an exercise closes a simulated response body.
type ReadCloser struct {
	io.Reader
	OnClose func() error
}

func (r ReadCloser) Close() error { return r.OnClose() }
