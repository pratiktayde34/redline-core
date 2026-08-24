package db

import (
	"database/sql"
)

// DAO encapsulates data access logic
type DAO struct {
	db *sql.DB
}

func NewDAO(db *sql.DB) *DAO {
	return &DAO{db: db}
}

// User methods
func (d *DAO) CreateUser(u *User) error {
	query := `INSERT INTO users (id, username, password_hash) VALUES (?, ?, ?)`
	_, err := d.db.Exec(query, u.ID, u.Username, u.PasswordHash)
	return err
}

func (d *DAO) GetUserByUsername(username string) (*User, error) {
	query := `SELECT id, username, password_hash, session_token, created_at FROM users WHERE username = ?`
	row := d.db.QueryRow(query, username)

	var u User
	var sessionToken sql.NullString
	
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &sessionToken, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	if sessionToken.Valid {
		u.SessionToken = &sessionToken.String
	}
	return &u, nil
}

// HasUsers checks if there are any users in the system (useful for setup)
func (d *DAO) HasUsers() (bool, error) {
	var count int
	err := d.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
