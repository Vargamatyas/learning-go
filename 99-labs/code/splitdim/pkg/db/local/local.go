package local

import (
	"errors"
	"sort"
	"sync"

	"splitdim/pkg/api"
)

type localDB struct {
	mu       sync.RWMutex
	accounts map[string]int
}

// NewDataLayer creates an empty in-memory balance sheet.
func NewDataLayer() api.DataLayer {
	return &localDB{accounts: make(map[string]int)}
}

func (db *localDB) Transfer(transfer api.Transfer) error {
	if transfer.Sender == transfer.Receiver {
		return errors.New("sender and receiver must differ")
	}

	db.mu.Lock()
	defer db.mu.Unlock()
	db.accounts[transfer.Sender] += transfer.Amount
	db.accounts[transfer.Receiver] -= transfer.Amount
	return nil
}

func (db *localDB) AccountList() ([]api.Account, error) {
	db.mu.RLock()
	accounts := make([]api.Account, 0, len(db.accounts))
	for holder, balance := range db.accounts {
		accounts = append(accounts, api.Account{Holder: holder, Balance: balance})
	}
	db.mu.RUnlock()

	sort.Slice(accounts, func(i, j int) bool {
		return accounts[i].Holder < accounts[j].Holder
	})
	return accounts, nil
}

func (db *localDB) Clear() ([]api.Transfer, error) {
	accounts, err := db.AccountList()
	if err != nil {
		return nil, err
	}

	var debtors, creditors []api.Account
	total := 0
	for _, account := range accounts {
		total += account.Balance
		switch {
		case account.Balance < 0:
			debtors = append(debtors, account)
		case account.Balance > 0:
			creditors = append(creditors, account)
		}
	}
	if total != 0 {
		return nil, errors.New("account balances do not sum to zero")
	}

	transfers := []api.Transfer{}
	// Pair balances from the snapshot. Each payment settles at least one account.
	for len(debtors) > 0 && len(creditors) > 0 {
		debtor, creditor := &debtors[0], &creditors[0]
		amount := creditor.Balance
		if debtor.Balance > -amount {
			amount = -debtor.Balance
		}
		transfers = append(transfers, api.Transfer{
			Sender: debtor.Holder, Receiver: creditor.Holder, Amount: amount,
		})
		debtor.Balance += amount
		creditor.Balance -= amount
		if debtor.Balance == 0 {
			debtors = debtors[1:]
		}
		if creditor.Balance == 0 {
			creditors = creditors[1:]
		}
	}
	return transfers, nil
}

func (db *localDB) Reset() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.accounts = make(map[string]int)
	return nil
}
