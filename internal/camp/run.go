package camp

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Case struct{ Name, State string }
type Result struct {
	State, Digest, Output string
	Race                  bool
	Cases                 []Case
	At                    time.Time
}

func fingerprint(l Lesson) (string, error) {
	files, err := filepath.Glob(filepath.Join(l.Dir, "*.go"))
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, p := range files {
		data, err := os.ReadFile(p)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s %d\n", filepath.Base(p), len(data))
		h.Write(data)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func statePath(root string, l Lesson, race bool) string {
	suffix := ".json"
	if race {
		suffix = ".race.json"
	}
	return filepath.Join(root, ".camp", l.ID+suffix)
}

func ReadResult(root string, l Lesson, race bool) Result {
	var r Result
	data, err := os.ReadFile(statePath(root, l, race))
	if err != nil || json.Unmarshal(data, &r) != nil {
		return Result{State: "new"}
	}
	digest, err := fingerprint(l)
	if err != nil || digest != r.Digest {
		r.State = "changed"
	}
	return r
}

func save(root string, l Lesson, r Result) error {
	p := statePath(root, l, r.Race)
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(p), ".result-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(r)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), p)
}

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
		middle = "\n…省略中间的测试输出…\n"
	}
	return strings.ToValidUTF8(string(w.head)+middle+string(w.tail), "�")
}

func Run(ctx context.Context, root string, l Lesson, race bool) (Result, error) {
	digest, err := fingerprint(l)
	if err != nil {
		return Result{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	args := []string{"test", "-json", "-count=1", "-timeout=10s"}
	if race {
		args = append(args, "-race")
	}
	args = append(args, ".")
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = l.Dir
	cmd.WaitDelay = 2 * time.Second
	prepareTestCommand(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return Result{}, err
	}
	var stderr boundedLog
	cmd.Stderr = &stderr
	if err = cmd.Start(); err != nil {
		return Result{}, err
	}
	stopRead := context.AfterFunc(ctx, func() { _ = stdout.Close() })
	defer stopRead()
	var log boundedLog
	var cases []Case
	testIndex := make(map[string]int)
	scanner := bufio.NewScanner(stdout)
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
	scanErr := scanner.Err()
	if scanErr != nil {
		_ = cmd.Cancel()
	}
	err = cmd.Wait()
	if ctx.Err() != nil {
		return Result{}, ctx.Err()
	}
	if scanErr != nil {
		return Result{}, fmt.Errorf("读取测试事件：%w", scanErr)
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return Result{}, err
	}
	errText := stderr.String()
	if race && err != nil && len(cases) == 0 && (strings.Contains(errText, "-race requires cgo") || strings.Contains(errText, "-race is not supported")) {
		return Result{}, fmt.Errorf("此 Go 环境无法启用竞态检测：%s", strings.TrimSpace(errText))
	}
	log.Write([]byte(errText))
	r := Result{State: "green", Race: race, Digest: digest, At: time.Now(), Cases: cases, Output: log.String()}
	passed := false
	for _, c := range cases {
		if c.State == "pass" {
			passed = true
			break
		}
	}
	if err != nil || !passed {
		r.State = "red"
	}
	if err == nil && !passed {
		r.Output += "\n没有执行成功的测试用例。\n"
	}
	if now, e := fingerprint(l); e != nil || now != digest {
		r.State = "changed"
		return r, nil
	}
	if err := save(root, l, r); err != nil {
		return r, fmt.Errorf("记录测试结果：%w", err)
	}
	return r, nil
}

func label(r Result) string {
	switch r.State {
	case "green":
		if r.Race {
			return "绿灯·race"
		}
		return "绿灯"
	case "red":
		return "红灯"
	case "changed":
		return "已改待测"
	}
	return "待练"
}
