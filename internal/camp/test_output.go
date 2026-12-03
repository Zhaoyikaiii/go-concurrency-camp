package camp

import (
	"bufio"
	"encoding/json"
	"io"
	"strings"

	"concurrency.camp/internal/i18n"
)

// Keep the start of a trace and its final diagnostics, even for noisy exercises.
type boundedLog struct {
	head, tail []byte
	truncated  bool
}

func (w *boundedLog) Write(p []byte) (int, error) {
	const half = 12 * 1024
	n := len(p)
	take := min(half-len(w.head), n)
	w.head = append(w.head, p[:take]...)
	p = p[take:]
	if excess := len(w.tail) + len(p) - half; excess > 0 {
		w.truncated = true
		if len(p) >= half {
			w.tail = append(w.tail[:0], p[len(p)-half:]...)
			return n, nil
		}
		w.tail = w.tail[:copy(w.tail, w.tail[excess:])]
	}
	w.tail = append(w.tail, p...)
	return n, nil
}

func (w *boundedLog) String() string {
	middle := ""
	if w.truncated {
		middle = i18n.Text("test.output.omitted")
	}
	return strings.ToValidUTF8(string(w.head)+middle+string(w.tail), "�")
}

func collectTestOutput(r io.Reader) (boundedLog, []Case, error) {
	var log boundedLog
	var cases []Case
	testIndex := make(map[string]int)
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 8192), 2*1024*1024)
	for scanner.Scan() {
		var ev struct{ Action, Test, Output string }
		if json.Unmarshal(scanner.Bytes(), &ev) != nil {
			log.Write(append([]byte(scanner.Text()), '\n'))
			continue
		}
		if ev.Output != "" {
			log.Write([]byte(ev.Output))
		}
		if ev.Test == "" {
			continue
		}
		switch ev.Action {
		case "run", "pass", "fail", "skip":
			i, ok := testIndex[ev.Test]
			if !ok {
				i = len(cases)
				testIndex[ev.Test] = i
				cases = append(cases, Case{Name: ev.Test})
			}
			// A panicking worker or a timeout can end the process before a
			// terminal event for the active test is emitted.
			if ev.Action == "run" {
				cases[i].State = "interrupted"
			} else {
				cases[i].State = ev.Action
			}
		}
	}
	return log, cases, scanner.Err()
}
