package internal

import (
	"errors"
	"time"

	"github.com/vhgomes/wallet-go/pkg/logging"
)

type UserID int64
type AccountID int64
type TxType string

const (
	TxDeposit  TxType = "deposit"
	TxWithdraw TxType = "withdraw"
	TxTransfer TxType = "transfer"
)

type User struct {
	ID    UserID `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

type Account struct {
	ID      AccountID `json:"id"`
	UserID  UserID    `json:"user_id"`
	Balance int64     `json:"balance"`
}

// TODO: será transferido para outro arquivo.

type Transaction struct {
	ID        int64      `json:"id"`
	AccountID AccountID  `json:"account_id"`
	Amount    int64      `json:"amount"`
	Type      TxType     `json:"type"`
	From      *AccountID `json:"from,omitempty"`
	To        *AccountID `json:"to,omitempty"`
	Timestamp time.Time  `json:"timestamp"`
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
