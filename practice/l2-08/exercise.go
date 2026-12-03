// L2-08 账户开立、存取与销户
package exercise

type Account struct{}

func NewAccount(balance int) *Account {
	panic("TODO: NewAccount")
}

func (a *Account) Withdraw(amount int) bool {
	panic("TODO: Withdraw")
}

func (a *Account) Close() bool {
	panic("TODO: Close")
}

func (a *Account) Balance() int {
	panic("TODO: Balance")
}
