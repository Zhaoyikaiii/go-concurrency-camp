// L4-26 免费用户的累计处理预算
package exercise

import "time"

type Budget struct{}

func NewBudget(limit time.Duration) *Budget {
	panic("TODO: NewBudget")
}

func (b *Budget) Reserve(user string, want time.Duration, paid bool) time.Duration {
	panic("TODO: Reserve")
}

func (b *Budget) Refund(user string, unused time.Duration) {
	panic("TODO: Refund")
}
