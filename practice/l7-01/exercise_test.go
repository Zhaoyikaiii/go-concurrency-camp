package exercise

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestHalfCloseAndDrain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		requestR, requestW := io.Pipe()
		replyR, replyW := io.Pipe()
		peer := check.Run(func() {
			defer replyW.Close()
			defer requestR.Close()
			_, _ = io.Copy(replyW, requestR)
		})
		var output bytes.Buffer
		err := EchoSession(struct {
			io.Reader
			check.HalfWriter
		}{replyR, check.HalfWriter{PipeWriter: requestW}}, strings.NewReader("one\ntwo\n"), &output)
		check.Equal(t, err, nil)
		check.Equal(t, output.String(), "one\ntwo\n")
		<-peer
	})
}

func TestUploadError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r, w := io.Pipe()
		defer r.Close()
		defer w.Close()
		conn := struct {
			io.Reader
			check.HalfWriter
		}{strings.NewReader(""), check.HalfWriter{PipeWriter: w}}
		check.True(t, EchoSession(conn, check.ErrorReader{}, io.Discard) != nil, "读取输入失败应返回错误")
	})
}
