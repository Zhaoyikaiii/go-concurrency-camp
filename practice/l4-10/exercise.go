// L4-10 在调用链内传递请求标识
package exercise

import "context"

func WithID(ctx context.Context, id string) context.Context {
	panic("TODO: WithID")
}

func ID(ctx context.Context) string {
	panic("TODO: ID")
}
