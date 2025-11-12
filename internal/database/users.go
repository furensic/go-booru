package database

import (
	"context"
	"database/sql"
	"fmt"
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

// TODO: Insert blank biography. Should not matter too much though
func (m *UserModel) Create(u *User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "INSERT INTO users (username, email, password, date_registered) VALUES ($1, $2, $3, $4) RETURNING id"

	return m.DB.QueryRowContext(ctx, query, u.Username, u.Email, u.Password, u.DateRegistered).Scan(&u.Id)
}

// TODO: Return date_registered and biography of user
func (m *UserModel) Get(id int) (*User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "SELECT id, username, email, COALESCE(biography, '') FROM users WHERE id = $1" // Using COALESCE always returns a string. It seems that the .Scan() method returns sql.ErrNoRows if the field is empty (which in the case of the biography is always true unless the user manually updated its biography)

	var user User

	err := m.DB.QueryRowContext(ctx, query, id).Scan(&user.Id, &user.Username, &user.Email, &user.Biography)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	fmt.Println(user)

	return &user, nil
}
