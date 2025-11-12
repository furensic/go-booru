package database

import (
	"context"
	"database/sql"
	"time"
)

type UserModel struct {
	DB *sql.DB
}

type User struct {
	Id             int    `json:"id"`
	Username       string `json:"username"`
	Email          string `json:"email"`
	Password       string `json:"-"` // remove password field from JSON
	DateRegistered string `json:"date_registered"`
	Biography      string `json:"biography"`
}

func (m *UserModel) Create(u *User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "INSERT INTO users (username, email, password) VALUES ($1, $2, $3) RETURNING id"

	return m.DB.QueryRowContext(ctx, query, u.Username, u.Email, u.Password).Scan(&u.Id)
}

func (m *UserModel) Get(id int) (*User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "SELECT id, username, email FROM users WHERE id = $1"

	var user User

	err := m.DB.QueryRowContext(ctx, query, id).Scan(&user.Id, &user.Username, &user.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}
