package accounts

import (
	"database/sql"

	"github.com/vhgomes/wallet-go/internal/users"
)

type AccountRepository struct {
	sql      *sql.DB
	userRepo *users.UserRepository
}

func NewAccountRepository(sql *sql.DB, userRepo *users.UserRepository) *AccountRepository {
	return &AccountRepository{sql: sql, userRepo: userRepo}
}

func (r *AccountRepository) CreateAccount(userID int, balance float64) (*Account, error) {
	account := &Account{UserID: int64(userID), Balance: int64(balance)}
	_, err := r.sql.Exec("INSERT INTO accounts (user_id, balance) VALUES ($1, $2)", account.UserID, account.Balance)
	if err != nil {
		return nil, err
	}
	return account, nil
}

func (r *AccountRepository) GetAccount(userID int) (*Account, error) {
	account := &Account{}
	err := r.sql.QueryRow("SELECT id, user_id, balance FROM accounts WHERE user_id = $1", userID).Scan(&account.ID, &account.UserID, &account.Balance)
	if err != nil {
		return nil, err
	}
	return account, nil
}

func (r *AccountRepository) UpdateAccount(account *Account) error {
	_, err := r.sql.Exec("UPDATE accounts SET balance = $1 WHERE id = $2", account.Balance, account.ID)
	return err
}
