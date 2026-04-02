package atm

import "errors"

var (
	ErrInvalidState     = errors.New("invalid state")
	ErrAccountNotFound  = errors.New("account not found")
	ErrInsufficientCash = errors.New("insufficient cash")
)
