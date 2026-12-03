// L4-03 取消一个被阻塞的生成器
package exercise

import "context"

func Generate(ctx context.Context, values ...int) <-chan int {
	panic("TODO: Generate")
}

func Square(ctx context.Context, in <-chan int) <-chan int {
	panic("TODO: Square")
}
