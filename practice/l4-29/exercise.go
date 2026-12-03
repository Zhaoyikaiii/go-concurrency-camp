// L4-29 按任务上限重试
package exercise

import "context"

type Job struct {
	Retries int
	Run     func(context.Context) error
}

func RetryAll(ctx context.Context, n int, jobs []Job) []error {
	panic("TODO: RetryAll")
}
