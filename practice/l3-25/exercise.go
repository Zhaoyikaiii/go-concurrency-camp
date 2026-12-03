// L3-25 流经过时旁路记录
package exercise

import "context"

func Tap(ctx context.Context, in <-chan int, record func(int)) <-chan int {
	panic("TODO: Tap")
}

func Drain(ctx context.Context, in <-chan int) {
	panic("TODO: Drain")
}
