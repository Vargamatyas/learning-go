package local

import (
	"errors"
	"sort"
	"sync"

	"splitdim/pkg/api"
	"splitdim/pkg/clear"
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

	return clear.Clear(accounts)
}

func (db *localDB) Reset() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.accounts = make(map[string]int)
	return nil
}
