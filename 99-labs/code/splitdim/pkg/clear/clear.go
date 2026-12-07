package clear

import (
	"errors"

	"splitdim/pkg/api"
)

// Clear returns the payments that settle the supplied account balances.
func Clear(accounts []api.Account) ([]api.Transfer, error) {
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
