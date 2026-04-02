package interfaces

import (
	"context"
	"simple-atm/internal/share"
)

type Bank interface {
	// return true if pin is valid
	VerifyPin(ctx context.Context, card *share.Card, pin string) (bool, error)

	// return accounts
	GetAccounts(ctx context.Context, card *share.Card) ([]*share.Account, error)

	// return current balance
	GetBalance(ctx context.Context, account *share.Account) (int, error)

	// return new balance
	Withdraw(ctx context.Context, account *share.Account, amount int) (int, error)

	// return new balance
	Deposit(ctx context.Context, account *share.Account, amount int) (int, error)
}
