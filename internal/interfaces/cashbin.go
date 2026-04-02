package interfaces

type CashBin interface {
	CanDispense(amount int) bool
	Dispense(amount int) error
	Deposit(amount int) error
}
