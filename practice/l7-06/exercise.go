// L7-06 可取消的同站爬虫与离线镜像
package exercise

import "context"

func Mirror(ctx context.Context, start string, fetch func(context.Context, string) ([]string, error)) (map[string][]string, error) {
	panic("TODO: Mirror")
}
