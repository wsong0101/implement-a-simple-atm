package interfaces

import (
	"simple-atm/internal/share"
)

type Bank interface {
	// return true if pin is valid
	VerifyPin(card *share.Card, pin string) (bool, error)

	// return accounts
	GetAccounts(card *share.Card) ([]*share.Account, error)

	// return current balance
	GetBalance(account *share.Account) (int, error)

	// return new balance
	Withdraw(account *share.Account, amount int) (int, error)

	// return new balance
	Deposit(account *share.Account, amount int) (int, error)
}
