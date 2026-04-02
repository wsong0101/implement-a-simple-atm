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

	if ret, err := bank.VerifyPin(ctx, card, "1234"); assert.Nil(t, err) {
		assert.Equal(t, true, ret)
	}

	if ret, err := bank.VerifyPin(ctx, card, "1235"); assert.Nil(t, err) {
		assert.Equal(t, false, ret)
	}

	accounts, err := bank.GetAccounts(ctx, card)
	assert.Nil(t, err)
	assert.Equal(t, 2, len(accounts))

	if ret, err := bank.GetBalance(ctx, accounts[0]); assert.Nil(t, err) {
		assert.Equal(t, 1000, ret)
	}

	if ret, err := bank.Withdraw(ctx, accounts[0], 100); assert.Nil(t, err) {
		assert.Equal(t, 900, ret)
	}

	if ret, err := bank.Deposit(ctx, accounts[0], 100); assert.Nil(t, err) {
		assert.Equal(t, 1000, ret)
	}
}
