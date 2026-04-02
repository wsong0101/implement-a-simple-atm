package interfaces

import (
	"context"
	"simple-atm/internal/share"
)

type Bank interface {
	// return session token if pin is valid
	VerifyPin(ctx context.Context, card *share.Card, pin string) (string, error)

	// return accounts
	GetAccounts(ctx context.Context, token string, card *share.Card) ([]*share.Account, error)

	// return current balance
	GetBalance(ctx context.Context, token string, account *share.Account) (int, error)

	// return new balance
	Withdraw(ctx context.Context, token string, account *share.Account, amount int) (int, error)

	// return new balance
	Deposit(ctx context.Context, token string, account *share.Account, amount int) (int, error)
}
