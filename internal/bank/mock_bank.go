package bank

import (
	"context"
	"errors"
	"simple-atm/internal/interfaces"
	"simple-atm/internal/share"
)

type MockBank struct {
	interfaces.Bank

	cards    map[string]*share.Card
	accounts map[string](*share.Account)
	pins     map[string]string
}

func NewMockBank() *MockBank {
	cards := make(map[string]*share.Card)
	accounts := make(map[string]*share.Account)
	pins := make(map[string]string)

	accounts["account_num_1"] = &share.Account{
		ID:      "account_num_1",
		Balance: 1000,
	}
	accounts["account_num_2"] = &share.Account{
		ID:      "account_num_2",
		Balance: 2000,
	}

	cards["card_num_1"] = &share.Card{
		Number:   "card_num_1",
		Accounts: []*share.Account{accounts["account_num_1"], accounts["account_num_2"]},
	}

	pins["card_num_1"] = "1234"

	return &MockBank{
		cards:    cards,
		accounts: accounts,
		pins:     pins,
	}
}

func (b *MockBank) VerifyPin(ctx context.Context, card *share.Card, pin string) (string, error) {
	if card == nil {
		return "", errors.New("card is nil")
	}
	if _, ok := b.cards[card.Number]; !ok {
		return "", errors.New("card not found")
	}
	if b.pins[card.Number] != pin {
		return "", errors.New("invalid pin")
	}
	return "session_token_1", nil
}

func (b *MockBank) GetAccounts(ctx context.Context, token string, card *share.Card) ([]*share.Account, error) {
	if card == nil {
		return nil, errors.New("card is nil")
	}
	if _, ok := b.cards[card.Number]; !ok {
		return nil, errors.New("card not found")
	}
	return b.cards[card.Number].Accounts, nil
}

func (b *MockBank) GetBalance(ctx context.Context, token string, account *share.Account) (int, error) {
	if account == nil {
		return 0, errors.New("account is nil")
	}
	if _, ok := b.accounts[account.ID]; !ok {
		return 0, errors.New("account not found")
	}
	return account.Balance, nil
}

func (b *MockBank) Withdraw(ctx context.Context, token string, account *share.Account, amount int) (int, error) {
	if account == nil {
		return 0, errors.New("account is nil")
	}
	if _, ok := b.accounts[account.ID]; !ok {
		return 0, errors.New("account not found")
	}
	if account.Balance < amount {
		return 0, errors.New("insufficient balance")
	}
	account.Balance -= amount
	return account.Balance, nil
}

func (b *MockBank) Deposit(ctx context.Context, token string, account *share.Account, amount int) (int, error) {
	if account == nil {
		return 0, errors.New("account is nil")
	}
	if _, ok := b.accounts[account.ID]; !ok {
		return 0, errors.New("account not found")
	}
	account.Balance += amount
	return account.Balance, nil
}
