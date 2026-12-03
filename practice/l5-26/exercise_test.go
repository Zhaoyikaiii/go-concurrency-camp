package exercise

import (
	"bytes"
	"flag"
	"os"
	"testing"

	"concurrency.camp/practice/internal/check"
)

var tracePath = flag.String("camp.trace", "", "将本次执行跟踪另存为文件")

func TestTraceFile(t *testing.T) {
	// The runtime trace spans the process, including its own background
	// goroutines. Exercise it on the real runtime.
	var buf bytes.Buffer
	ran := false
	err := Trace(&buf, func() {
		ran = true
		done := make(chan struct{})
		go func() { close(done) }()
		<-done
	})
	check.Equal(t, err, nil)
	check.True(t, ran && bytes.HasPrefix(buf.Bytes(), []byte("go 1.")) && buf.Len() > 32, "需要实际的执行跟踪文件")
	if *tracePath != "" {
		if err := os.WriteFile(*tracePath, buf.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
	}
}
