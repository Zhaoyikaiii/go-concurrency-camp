// L4-23 漏桶与过载
package exercise

type Leaky struct{}

func NewLeaky(capacity int, ticks <-chan struct{}, handle func(int)) *Leaky {
	panic("TODO: NewLeaky")
}

func (l *Leaky) Offer(v int) bool {
	panic("TODO: Offer")
}

func (l *Leaky) Close() {
	panic("TODO: Close")
}
