package kvstore

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"time"

	"resilient"

	clientapi "kvstore/pkg/api"
	"kvstore/pkg/client"

	"splitdim/pkg/api"
	"splitdim/pkg/clear"
)

var defaultBackoff = resilient.Backoff{
	Base: 50 * time.Millisecond, Cap: 500 * time.Millisecond, Jitter: 1, NumTrials: 4,
}

type kvstore struct {
	client.Client
}

// NewDataLayer stores SplitDim balances in a shared key-value store.
func NewDataLayer(addr string) api.DataLayer {
	return &kvstore{Client: client.NewClient(addr)}
}

func (db *kvstore) setBalance(user string, amount int) error {
	value, err := db.Get(user)
	if err != nil {
		return err
	}
	balance := 0
	if value.Version != 0 {
		balance, err = strconv.Atoi(value.Value)
		if err != nil {
			return fmt.Errorf("invalid balance for %q: %w", user, err)
		}
	}
	value.Value = strconv.Itoa(balance + amount)
	return db.Put(clientapi.VersionedKeyValue{Key: user, VersionedValue: value})
}

func (db *kvstore) Transfer(transfer api.Transfer) error {
	if transfer.Sender == "" || transfer.Receiver == "" || transfer.Sender == transfer.Receiver {
		return errors.New("invalid transfer")
	}

	if err := resilient.WithRetry(db.setBalanceForUser(transfer.Sender, transfer.Amount), defaultBackoff)(); err != nil {
		return fmt.Errorf("update sender balance: %w", err)
	}

	if err := resilient.WithRetry(db.setBalanceForUser(transfer.Receiver, -transfer.Amount), defaultBackoff)(); err != nil {
		rollback := defaultBackoff
		rollback.NumTrials = 8
		// The sender was already updated. Retry the compensating write before reporting failure.
		if undoErr := resilient.WithRetry(db.setBalanceForUser(transfer.Sender, -transfer.Amount), rollback)(); undoErr != nil {
			return fmt.Errorf("inconsistent balances: update receiver failed (%v) and undoing sender update failed: %w", err, undoErr)
		}
		return fmt.Errorf("update receiver balance: %w", err)
	}
	return nil
}

func (db *kvstore) setBalanceForUser(user string, amount int) resilient.Closure {
	return func() error { return db.setBalance(user, amount) }
}

func (db *kvstore) AccountList() ([]api.Account, error) {
	values, err := db.List()
	if err != nil {
		return nil, err
	}
	accounts := make([]api.Account, 0, len(values))
	for _, value := range values {
		balance, err := strconv.Atoi(value.Value)
		if err != nil {
			return nil, fmt.Errorf("invalid balance for %q: %w", value.Key, err)
		}
		accounts = append(accounts, api.Account{Holder: value.Key, Balance: balance})
	}
	sort.Slice(accounts, func(i, j int) bool {
		return accounts[i].Holder < accounts[j].Holder
	})
	return accounts, nil
}

func (db *kvstore) Clear() ([]api.Transfer, error) {
	accounts, err := db.AccountList()
	if err != nil {
		return nil, err
	}
	return clear.Clear(accounts)
}
