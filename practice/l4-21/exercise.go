// L4-21 带突发容量的令牌桶
package exercise

import (
	"context"
	"time"
)

type Bucket struct{}

func NewBucket(burst int, interval time.Duration) *Bucket {
	panic("TODO: NewBucket")
}

func (b *Bucket) Wait(ctx context.Context) error {
	panic("TODO: Wait")
}

func (b *Bucket) Close() {
	panic("TODO: Close")
}
