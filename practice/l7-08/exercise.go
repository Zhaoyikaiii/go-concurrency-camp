// L7-08 受限并发的文件摘要树
package exercise

import (
	"context"
	"crypto/md5"
)

func Digests(ctx context.Context, paths []string, limit int, read func(context.Context, string) ([]byte, error)) (map[string][md5.Size]byte, error) {
	panic("TODO: Digests")
}
