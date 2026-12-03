// L4-13 每类搜索取最快副本
package exercise

import "context"

type Replica func(context.Context) string

func Search(ctx context.Context, groups [][]Replica) ([]string, error) {
	panic("TODO: Search")
}
