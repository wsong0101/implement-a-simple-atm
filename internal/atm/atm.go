package atm

import (
	"context"
	"simple-atm/internal/bank"
	"simple-atm/internal/cashbin"
	"simple-atm/internal/interfaces"
	"simple-atm/internal/share"
)

type ATM struct {
	state   State
	bank    interfaces.Bank
	session *Session
	cashbin interfaces.CashBin
}

func NewATM() *ATM {
	// TODO: replace mock bank and mock cashbin with real impls
	bank := bank.NewMockBank()
	cashbin := cashbin.NewMockCashBin()

	return &ATM{
		state:   StateIdle,
		bank:    bank,
		cashbin: cashbin,
	}
}

func (a *ATM) GetState() State {
	return a.state
}

func (a *ATM) InsertCard(cardNum string) error {
	if a.state != StateIdle {
		return ErrInvalidState
	}

	a.session = NewSession(&share.Card{Number: cardNum})
	a.state = StateWaitingForPin
	return nil
}

func (a *ATM) EnterPin(pin string) error {
	if a.state != StateWaitingForPin {
		return ErrInvalidState
	}

	// TODO: pin need to be encrypted
	token, err := a.bank.VerifyPin(context.Background(), a.session.Card.Number, pin)
	if err != nil {
		return err
	}

	a.session.Token = token

	// fetch accounts
	accounts, err := a.bank.GetAccounts(context.Background(), a.session.Token, a.session.Card.Number)
	if err != nil {
		return err
	}
	a.session.AvailableAccounts = accounts
	a.state = StateWaitingForAccountSelection
	return nil
}

func (a *ATM) SelectAccount(accountID string) error {
	if a.state != StateWaitingForAccountSelection {
		return ErrInvalidState
	}

	for _, account := range a.session.AvailableAccounts {
		if account.ID == accountID {
			a.session.SelectedAccount = account
			break
		}
	}

	if a.session.SelectedAccount == nil {
		return ErrAccountNotFound
	}

	a.state = StateReady
	return nil
}

func (a *ATM) GetBalance() (int, error) {
	if a.state != StateReady {
		return 0, ErrInvalidState
	}

	balance, err := a.bank.GetBalance(context.Background(), a.session.Token, a.session.SelectedAccount.ID)
	if err != nil {
		return 0, err
	}

	return balance, nil
}

func (a *ATM) Withdraw(amount int) error {
	if a.state != StateReady {
		return ErrInvalidState
	}

	if !a.cashbin.CanDispense(amount) {
		return ErrInsufficientCash
	}

	_, err := a.bank.Withdraw(context.Background(), a.session.Token, a.session.SelectedAccount.ID, amount)
	if err != nil {
		return err
	}

	// dispense cash
	if err := a.cashbin.Dispense(amount); err != nil {
		// TODO: rollback bank transaction
		return err
	}

	return nil
}

func (a *ATM) Deposit(amount int) error {
	if a.state != StateReady {
		return ErrInvalidState
	}

	// deposit cash
	if err := a.cashbin.Deposit(amount); err != nil {
		return err
	}

	_, err := a.bank.Deposit(context.Background(), a.session.Token, a.session.SelectedAccount.ID, amount)
	if err != nil {
		// TODO: rollback cashbin transaction
		return err
	}

	return nil
}

func (a *ATM) EjectCard() error {
	a.state = StateIdle

	a.session = nil

	return nil
}
