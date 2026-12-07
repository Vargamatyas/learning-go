package api

// Transfer represents a payment from Sender to Receiver.
type Transfer struct {
	Sender   string `json:"sender"`
	Receiver string `json:"receiver"`
	Amount   int    `json:"amount"`
}

// Account represents the current balance of a registered user.
type Account struct {
	Holder  string `json:"holder"`
	Balance int    `json:"balance"`
}

// DataLayer manages account balances and computes suggested repayments.
type DataLayer interface {
	Transfer(Transfer) error
	AccountList() ([]Account, error)
	Clear() ([]Transfer, error)
	Reset() error
}
