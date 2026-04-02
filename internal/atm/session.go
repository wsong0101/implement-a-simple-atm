package atm

import "simple-atm/internal/share"

type Session struct {
	Card              *share.Card
	AvailableAccounts []*share.Account
	SelectedAccount   *share.Account
	Token             string
}

func NewSession(card *share.Card) *Session {
	return &Session{
		Card: card,
	}
}
