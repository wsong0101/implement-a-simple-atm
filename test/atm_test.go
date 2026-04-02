package test

import (
	"simple-atm/internal/atm"
	"testing"

	"github.com/stretchr/testify/assert"
)

func setupATM(t *testing.T) *atm.ATM {
	t.Helper()

	cardNum := "card_num_1"

	// new atm
	a := atm.NewATM()
	assert.Equal(t, atm.StateIdle, a.GetState())

	// insert card
	err := a.InsertCard(cardNum)
	assert.NoError(t, err)
	assert.Equal(t, atm.StateWaitingForPin, a.GetState())

	// enter valid pin
	err = a.EnterPin("1234")
	assert.NoError(t, err)
	assert.Equal(t, atm.StateWaitingForAccountSelection, a.GetState())

	// select  account
	err = a.SelectAccount("account_id_1")
	assert.NoError(t, err)
	assert.Equal(t, atm.StateReady, a.GetState())

	return a
}

func TestATM_GetBalance(t *testing.T) {
	a := setupATM(t)

	// get balance
	balance, err := a.GetBalance()
	assert.NoError(t, err)
	assert.Equal(t, 1000, balance)
	assert.Equal(t, atm.StateReady, a.GetState())
}

func TestATM_Withdraw(t *testing.T) {
	a := setupATM(t)

	// withdraw
	err := a.Withdraw(100)
	assert.NoError(t, err)
	assert.Equal(t, atm.StateReady, a.GetState())

	// get balance
	balance, err := a.GetBalance()
	assert.NoError(t, err)
	assert.Equal(t, 900, balance)
	assert.Equal(t, atm.StateReady, a.GetState())
}

func TestATM_Withdraw_InsufficientBalance(t *testing.T) {
	a := setupATM(t)

	// withdraw
	err := a.Withdraw(10000)
	assert.Error(t, err)
	assert.Equal(t, atm.StateReady, a.GetState())

	// get balance
	balance, err := a.GetBalance()
	assert.NoError(t, err)
	assert.Equal(t, 1000, balance)
	assert.Equal(t, atm.StateReady, a.GetState())
}

func TestATM_Deposit(t *testing.T) {
	a := setupATM(t)

	// deposit
	err := a.Deposit(100)
	assert.NoError(t, err)
	assert.Equal(t, atm.StateReady, a.GetState())

	// get balance
	balance, err := a.GetBalance()
	assert.NoError(t, err)
	assert.Equal(t, 1100, balance)
	assert.Equal(t, atm.StateReady, a.GetState())
}

func TestATM_EjectCard(t *testing.T) {
	a := setupATM(t)

	// eject card
	err := a.EjectCard()
	assert.NoError(t, err)
	assert.Equal(t, atm.StateIdle, a.GetState())
}

func TestATM_InvalidState(t *testing.T) {
	a := setupATM(t)

	// insert card
	err := a.InsertCard("card_num_1")
	assert.Error(t, err)
	assert.Equal(t, atm.StateReady, a.GetState())

	// enter pin
	err = a.EnterPin("1234")
	assert.Error(t, err)
	assert.Equal(t, atm.StateReady, a.GetState())

	// select account
	err = a.SelectAccount("account_id_1")
	assert.Error(t, err)
	assert.Equal(t, atm.StateReady, a.GetState())
}

func TestATM_InvalidPin(t *testing.T) {
	a := atm.NewATM()

	// insert card
	err := a.InsertCard("card_num_1")
	assert.NoError(t, err)
	assert.Equal(t, atm.StateWaitingForPin, a.GetState())

	// enter invalid pin
	err = a.EnterPin("invalid_pin")
	assert.Error(t, err)
	assert.Equal(t, atm.StateWaitingForPin, a.GetState())
}

func TestATM_InvalidAccount(t *testing.T) {
	a := atm.NewATM()

	// insert card
	err := a.InsertCard("card_num_1")
	assert.NoError(t, err)
	assert.Equal(t, atm.StateWaitingForPin, a.GetState())

	// enter pin
	err = a.EnterPin("1234")
	assert.NoError(t, err)
	assert.Equal(t, atm.StateWaitingForAccountSelection, a.GetState())

	// select invalid account
	err = a.SelectAccount("invalid_account_id")
	assert.Error(t, err)
	assert.Equal(t, atm.StateWaitingForAccountSelection, a.GetState())
}
