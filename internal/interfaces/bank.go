package interfaces

import (
	"context"
	"simple-atm/internal/share"
)

type Bank interface {
	// return session token if pin is valid
	VerifyPin(ctx context.Context, cardNum string, pin string) (string, error)

	// return accounts
	GetAccounts(ctx context.Context, token string, cardNum string) ([]*share.Account, error)

	// return current balance
	GetBalance(ctx context.Context, token string, accountId string) (int, error)

	// return new balance
	Withdraw(ctx context.Context, token string, accountId string, amount int) (int, error)

	// return new balance
	Deposit(ctx context.Context, token string, accountId string, amount int) (int, error)
}
