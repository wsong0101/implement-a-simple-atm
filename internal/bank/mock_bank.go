package bank

import (
	"context"
	"errors"
	"simple-atm/internal/interfaces"
	"simple-atm/internal/share"
)

type MockBank struct {
	interfaces.Bank

	cards    map[string]*MockCard
	accounts map[string](*MockAccount)
}

type MockCard struct {
	number   string
	pin      string
	accounts []*MockAccount
}

type MockAccount struct {
	id      string
	balance int
}

func NewMockBank() *MockBank {
	cards := make(map[string]*MockCard)
	accounts := make(map[string]*MockAccount)

	accounts["account_num_1"] = &MockAccount{
		id:      "account_num_1",
		balance: 1000,
	}
	accounts["account_num_2"] = &MockAccount{
		id:      "account_num_2",
		balance: 2000,
	}

	cards["card_num_1"] = &MockCard{
		number:   "card_num_1",
		pin:      "1234",
		accounts: []*MockAccount{accounts["account_num_1"], accounts["account_num_2"]},
	}

	return &MockBank{
		cards:    cards,
		accounts: accounts,
	}
}

func (b *MockBank) VerifyPin(ctx context.Context, cardNum string, pin string) (string, error) {
	if _, ok := b.cards[cardNum]; !ok {
		return "", errors.New("card not found")
	}
	if b.cards[cardNum].pin != pin {
		return "", errors.New("invalid pin")
	}
	return "session_token_1", nil
}

func (b *MockBank) GetAccounts(ctx context.Context, token string, cardNum string) ([]*share.Account, error) {
	if _, ok := b.cards[cardNum]; !ok {
		return nil, errors.New("card not found")
	}

	accounts := make([]*share.Account, 0)
	for _, account := range b.cards[cardNum].accounts {
		accounts = append(accounts, &share.Account{
			ID: account.id,
		})
	}

	return accounts, nil
}

func (b *MockBank) GetBalance(ctx context.Context, token string, accountId string) (int, error) {
	if _, ok := b.accounts[accountId]; !ok {
		return 0, errors.New("account not found")
	}
	return b.accounts[accountId].balance, nil
}

func (b *MockBank) Withdraw(ctx context.Context, token string, accountId string, amount int) (int, error) {
	if _, ok := b.accounts[accountId]; !ok {
		return 0, errors.New("account not found")
	}
	if b.accounts[accountId].balance < amount {
		return 0, errors.New("insufficient balance")
	}
	b.accounts[accountId].balance -= amount
	return b.accounts[accountId].balance, nil
}

func (b *MockBank) Deposit(ctx context.Context, token string, accountId string, amount int) (int, error) {
	if _, ok := b.accounts[accountId]; !ok {
		return 0, errors.New("account not found")
	}
	b.accounts[accountId].balance += amount
	return b.accounts[accountId].balance, nil
}
