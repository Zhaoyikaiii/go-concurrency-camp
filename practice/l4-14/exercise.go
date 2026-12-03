// L4-14 首个错误取消同组任务
package exercise

import "context"

func FirstError(ctx context.Context, tasks ...func(context.Context) error) error {
	panic("TODO: FirstError")
}
