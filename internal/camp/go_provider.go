package camp

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const goFormatID = "go/v1"

// go/v1 is a single-file Go answer graded in a clean module with pinned tests.
type goProvider struct {
	manifest gradingManifest
}

func (goProvider) Format() ExerciseFormat {
	return ExerciseFormat{ID: goFormatID, Brief: "README.md", Answer: "exercise.go", Test: "exercise_test.go", Race: true}
}

func (p goProvider) VerifyReference(l Lesson, name string) ([]byte, error) {
	if filepath.Base(name) != name || (name != p.Format().Brief && !strings.HasSuffix(name, "_test.go")) {
		return nil, fmt.Errorf("题目 %s 没有这个参考文件：%s", l.ID, name)
	}
	return p.gradingFiles().verified(filepath.Dir(l.Dir), path.Join(filepath.Base(l.Dir), name))
}

func (p goProvider) Prepare(root string, l Lesson, source []byte) (Assessment, error) {
	files, err := p.gradingInputs(root, l)
	if err != nil {
		return nil, err
	}
	return goAssessment{lesson: filepath.Base(l.Dir), files: files, source: source}, nil
}

type goAssessment struct {
	lesson string
	files  map[string][]byte
	source []byte
}

func (a goAssessment) Digest() string { return gradingDigest(a.files, a.source) }

func (a goAssessment) Run(ctx context.Context, race bool) (Result, error) {
	dir, err := os.MkdirTemp("", "camp-grade-*")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(dir)
	if err := writeGradingModule(dir, a.lesson, a.files, a.source); err != nil {
		return Result{}, err
	}
	return runGoTest(ctx, filepath.Join(dir, a.lesson), race)
}

// GoExercises returns the built-in, versioned Go exercise pack.
func GoExercises() ExerciseProvider { return goProvider{} }

func (goProvider) FailureHint(r Result) string {
	switch {
	case strings.Contains(r.Output, "DATA RACE"):
		return "竞态报告中，两条调用栈访问的是哪个共享值？"
	case strings.Contains(r.Output, "test timed out") || strings.Contains(r.Output, "deadlock"):
		return "先找仍在等待的 goroutine。它要等谁发送、关闭或解锁？"
	case strings.Contains(r.Output, "[build failed]") || strings.Contains(r.Output, "undefined:"):
		return "先处理第一条编译错误，核对测试调用的参数和返回值。"
	case strings.Contains(r.Output, "TODO:"):
		return "先读失败测试的输入与第一条断言，从它调用的待实现函数开始。"
	default:
		return "比较失败断言的期望与实际值，找出最早出现差异的事件。"
	}
}
