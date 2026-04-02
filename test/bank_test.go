package test

import (
	"context"
	"simple-atm/internal/bank"
	"simple-atm/internal/share"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMockBank(t *testing.T) {
	ctx := context.Background()
	bank := bank.NewMockBank()

	card := &share.Card{
		Number: "card_num_1",
	}

	var token string
	if ret, err := bank.VerifyPin(ctx, card, "1234"); assert.Nil(t, err) {
		token = ret
	} else {
		assert.Fail(t, "failed to verify pin")
	}

	if ret, err := bank.VerifyPin(ctx, card, "1235"); assert.Nil(t, err) {
		assert.Equal(t, false, ret)
	}

	accounts, err := bank.GetAccounts(ctx, token, card)
	assert.Nil(t, err)
	assert.Equal(t, 2, len(accounts))

	if ret, err := bank.GetBalance(ctx, token, accounts[0]); assert.Nil(t, err) {
		assert.Equal(t, 1000, ret)
	}

	if ret, err := bank.Withdraw(ctx, token, accounts[0], 100); assert.Nil(t, err) {
		assert.Equal(t, 900, ret)
	}

	if ret, err := bank.Deposit(ctx, token, accounts[0], 100); assert.Nil(t, err) {
		assert.Equal(t, 1000, ret)
	}
}
