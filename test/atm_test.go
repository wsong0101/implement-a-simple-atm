package test

import (
	"testing"

	"simple-atm/internal/atm"

	"github.com/stretchr/testify/assert"
)

func TestATM(t *testing.T) {
	a := atm.NewATM()
	assert.Equal(t, atm.StateIdle, a.GetState())
	a.InsertCard()
	assert.Equal(t, atm.StateWaitingForPin, a.GetState())
	a.EnterPin("1234")
	assert.Equal(t, atm.StateWaitingForAccountSelection, a.GetState())
	a.SelectAccount("1234")
	assert.Equal(t, atm.StateReady, a.GetState())
	a.Withdraw(100)
	assert.Equal(t, atm.StateReady, a.GetState())
	a.Deposit(100)
	assert.Equal(t, atm.StateReady, a.GetState())
	a.GetBalance()
	assert.Equal(t, atm.StateReady, a.GetState())
	a.Cancel()
	assert.Equal(t, atm.StateIdle, a.GetState())
}
