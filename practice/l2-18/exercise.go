// L2-18 由一个 goroutine 管理账户
package exercise

type OwnerAccount struct{}

func NewOwnerAccount(balance int) *OwnerAccount {
	panic("TODO: NewOwnerAccount")
}

func (a *OwnerAccount) Withdraw(n int) bool {
	panic("TODO: Withdraw")
}

func (a *OwnerAccount) Close() {
	panic("TODO: Close")
}
