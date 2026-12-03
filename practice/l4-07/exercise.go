// L4-07 多生产者收到统一停机信号
package exercise

import "context"

func Producers(ctx context.Context, fns ...func(context.Context, chan<- int)) <-chan int {
	panic("TODO: Producers")
}
