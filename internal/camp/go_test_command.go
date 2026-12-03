package camp

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"concurrency.camp/internal/i18n"
)

func goTestCommand(ctx context.Context, dir string, race bool) *exec.Cmd {
	args := []string{"test", "-json", "-count=1", "-timeout=10s"}
	if race {
		args = append(args, "-race")
	}
	args = append(args, ".")
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GOWORK=off", "GOFLAGS=", "GOENV=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	cmd.WaitDelay = 2 * time.Second
	prepareTestCommand(cmd)
	return cmd
}

func runGoTest(ctx context.Context, dir string, race bool) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := goTestCommand(ctx, dir, race)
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
	log, cases, scanErr := collectTestOutput(stdout)
	if scanErr != nil {
		_ = cmd.Cancel()
	}
	err = cmd.Wait()
	if ctx.Err() != nil {
		return Result{}, ctx.Err()
	}
	if scanErr != nil {
		return Result{}, fmt.Errorf(i18n.Text("test.event.read"), scanErr)
	}
	return testResult(dir, race, log, cases, stderr.String(), err)
}

func testResult(dir string, race bool, log boundedLog, cases []Case, errText string, err error) (Result, error) {
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return Result{}, err
	}

	if race && err != nil && len(cases) == 0 && (strings.Contains(errText, "-race requires cgo") || strings.Contains(errText, "-race is not supported")) {
		return Result{}, fmt.Errorf(i18n.Text("test.race.unavailable"), strings.TrimSpace(errText))
	}
	log.Write([]byte(errText))
	// Go compiler output uses relative paths, while race reports and panics
	// may contain the temporary absolute path with either slash convention.
	output := strings.NewReplacer(dir+string(filepath.Separator), "", filepath.ToSlash(dir)+"/", "").Replace(log.String())
	r := Result{State: "green", Race: race, At: time.Now(), Cases: cases, Output: output}
	passed := slices.ContainsFunc(cases, func(c Case) bool { return c.State == "pass" })
	if err != nil || !passed {
		r.State = "red"
	}
	if err == nil && !passed {
		r.Output += i18n.Text("test.nonePassed")
	}
	return r, nil
}
