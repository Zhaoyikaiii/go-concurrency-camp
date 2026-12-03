// L7-11 计算一组文档的总行数
package exercise

import (
	"context"
	"io"
)

func TotalLines(ctx context.Context, names []string, open func(context.Context, string) (io.ReadCloser, error)) (int, error) {
	panic("TODO: TotalLines")
}
