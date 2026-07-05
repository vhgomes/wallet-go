package transactions

import (
	"errors"
	"time"

	"github.com/vhgomes/wallet-go/internal/users"
	"github.com/vhgomes/wallet-go/pkg/logging"
)

type TxType string

const (
	TxDeposit  TxType = "deposit"
	TxWithdraw TxType = "withdraw"
	TxTransfer TxType = "transfer"
)

type Transaction struct {
	ID        int64       `json:"id"`
	AccountID int64       `json:"account_id"`
	Amount    int64       `json:"amount"`
	Type      TxType      `json:"type"`
	From      *users.User `json:"from,omitempty"`
	To        *users.User `json:"to,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

func (t *Transaction) ValidateTransaction() error {
	if t.Amount <= 0 {
		logging.Info("Amount need to be greater than 0")
		return errors.New("amount must be positive")
	}

	if t.Type != TxDeposit && t.Type != TxWithdraw && t.Type != TxTransfer {
		logging.Info("Invalid transaction type")
		return errors.New("invalid transaction type")
	}

	logging.Info("Transaction validated successfully")
	return nil
}
