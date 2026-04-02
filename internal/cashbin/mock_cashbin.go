package cashbin

import (
	"simple-atm/internal/interfaces"
)

type MockCashBin struct {
	interfaces.CashBin
}

func NewMockCashBin() *MockCashBin {
	return &MockCashBin{}
}

func (c *MockCashBin) CanDispense(amount int) bool {
	return true
}

func (c *MockCashBin) Dispense(amount int) error {
	return nil
}

func (c *MockCashBin) Deposit(amount int) error {
	return nil
}
