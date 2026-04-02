package atm

type State string

const (
	StateIdle                       State = "idle"
	StateWaitingForPin              State = "waiting_for_pin"
	StateWaitingForAccountSelection State = "waiting_for_account_selection"
	StateReady                      State = "ready"
	StateProcessing                 State = "processing"
	StateError                      State = "error"
)
