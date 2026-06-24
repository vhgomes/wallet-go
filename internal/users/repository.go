package internal

import (
	"database/sql"

	"github.com/vhgomes/wallet-go/pkg/logging"
	"go.uber.org/zap"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CreateUser(user User) error {
	logging.Debug("Inserting user on db:", zap.String("name", user.Name), zap.String("email", user.Email))
	_, err := r.db.Exec("INSERT INTO users (name, email) VALUES (?, ?)", user.Name, user.Email)
	return err
}

func (r *UserRepository) UpdateUser(id int, user User) error {
	logging.Debug("Editing user on db:", zap.Int("id", id), zap.String("name", user.Name), zap.String("email", user.Email))
	_, err := r.db.Exec("UPDATE users SET email = ?, name = ? WHERE id = ?", user.Email, user.Name, id)
	return err
}

func (r *UserRepository) DeleteUser(id int) error {
	logging.Debug("Deleting user on db:", zap.Int("id", id))
	_, err := r.db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}

func (r *UserRepository) GetUser(id int) (*User, error) {
	logging.Debug("Getting user from db:", zap.Int("id", id))
	var user User
	err := r.db.QueryRow("SELECT id, email, name FROM users WHERE id = ?", id).Scan(&user.ID, &user.Email, &user.Name)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetAllUsers(page, pageSize int) ([]*User, error) {
	logging.Debug("Getting all users from db:", zap.Int("page", page), zap.Int("pageSize", pageSize))
	var users []*User
	rows, err := r.db.Query("SELECT id, email, name FROM users LIMIT ? OFFSET ?", pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Email, &user.Name); err != nil {
			return nil, err
		}
		users = append(users, &user)
	}
	return users, nil
}
