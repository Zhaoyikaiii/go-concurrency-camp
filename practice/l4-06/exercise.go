// L4-06 从无限流只取 n 项
package exercise

import "context"

func Repeat(ctx context.Context, fn func() int) <-chan int {
	panic("TODO: Repeat")
}

func Take(ctx context.Context, in <-chan int, n int) <-chan int {
	panic("TODO: Take")
}
