package mockbankgo

import (
	"simple-atm/internal/interfaces"
	"simple-atm/internal/share"
)

type MockBank struct {
	interfaces.Bank
}

func NewMockBank() *MockBank {
	return &MockBank{}
}

func (b *MockBank) VerifyPin(card *share.Card, pin string) (bool, error) {
	return true, nil
}

func (b *MockBank) GetAccounts(card *share.Card) ([]*share.Account, error) {
	return []*share.Account{}, nil
}

func (b *MockBank) GetBalance(account *share.Account) (int, error) {
	return 0, nil
}

func (b *MockBank) Withdraw(account *share.Account, amount int) (int, error) {
	return 0, nil
}

func (b *MockBank) Deposit(account *share.Account, amount int) (int, error) {
	return 0, nil
}
