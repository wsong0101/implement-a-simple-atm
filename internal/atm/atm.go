package atm

type ATM struct {
	state State
}

func NewATM() *ATM {
	return &ATM{
		state: StateIdle,
	}
}

func (a *ATM) GetState() State {
	return a.state
}

func (a *ATM) InsertCard() {
	if a.state != StateIdle {
		return
	}
	a.state = StateWaitingForPin
}

func (a *ATM) EnterPin(pin string) {
	if a.state != StateWaitingForPin {
		return
	}
	a.state = StateWaitingForAccountSelection
}

func (a *ATM) SelectAccount(accountID string) {
	if a.state != StateWaitingForAccountSelection {
		return
	}
	a.state = StateReady
}

func (a *ATM) Withdraw(amount int) {
	if a.state != StateReady {
		return
	}
	a.state = StateProcessing
	a.state = StateReady
}

func (a *ATM) Deposit(amount int) {
	if a.state != StateReady {
		return
	}
	a.state = StateProcessing
	a.state = StateReady
}

func (a *ATM) GetBalance() int {
	if a.state != StateReady {
		return 0
	}
	a.state = StateProcessing
	a.state = StateReady
	return 0
}

func (a *ATM) Cancel() {
	if a.state != StateReady {
		return
	}
	a.state = StateIdle
}

func (a *ATM) EjectCard() {
	if a.state != StateReady {
		return
	}
	a.state = StateIdle
}
