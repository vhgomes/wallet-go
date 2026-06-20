package internal

import "database/sql"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateUser(name, email string) error {
	_, err := r.db.Exec("INSERT INTO users (email) VALUES (?)", email)
	return err
}

func (r *Repository) EditUser(id int, name, email string) error {
	_, err := r.db.Exec("UPDATE users SET email = ? WHERE id = ?", name, email, id)
	return err
}

func (r *Repository) DeleteUser(id int) error {
	_, err := r.db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}

func (r *Repository) GetUser(id int) (*User, error) {
	var user User
	err := r.db.QueryRow("SELECT id, email FROM users WHERE id = ?", id).Scan(&user.ID, &user.Email)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) GetAllUsers(page, pageSize int) ([]*User, error) {
	var users []*User
	rows, err := r.db.Query("SELECT id, email FROM users LIMIT ? OFFSET ?", pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Email); err != nil {
			return nil, err
		}
		users = append(users, &user)
	}
	return users, nil
}
