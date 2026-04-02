package test

import (
	"context"
	"simple-atm/internal/bank"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMockBank(t *testing.T) {
	ctx := context.Background()
	bank := bank.NewMockBank()
	cardNum := "card_num_1"

	var token string
	if ret, err := bank.VerifyPin(ctx, cardNum, "1234"); assert.Nil(t, err) {
		token = ret
	} else {
		assert.Fail(t, "failed to verify pin")
	}

	if _, err := bank.VerifyPin(ctx, cardNum, "1235"); err == nil {
		assert.Fail(t, "failed to verify pin")
	}

	accounts, err := bank.GetAccounts(ctx, token, cardNum)
	assert.Nil(t, err)
	assert.Equal(t, 2, len(accounts))

	if ret, err := bank.GetBalance(ctx, token, accounts[0].ID); assert.Nil(t, err) {
		assert.Equal(t, 1000, ret)
	}

	if ret, err := bank.Withdraw(ctx, token, accounts[0].ID, 100); assert.Nil(t, err) {
		assert.Equal(t, 900, ret)
	}

	if ret, err := bank.Deposit(ctx, token, accounts[0].ID, 100); assert.Nil(t, err) {
		assert.Equal(t, 1000, ret)
	}
}
