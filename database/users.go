package database

import (
	"context"
	"fmt"

	"github.com/BosBJJ/volunteer_app/models"
	"github.com/jackc/pgx/v5"
)

func SaveUser(ctx context.Context, conn *pgx.Conn, user models.UserData) (int, error) {
	query := `INSERT INTO users (role, email, username, password_hash) VALUES ($1, $2, $3, $4) RETURNING id`
	if !user.UserRole.Valid() {
		return 0, fmt.Errorf("invalid role")
	}
	row := conn.QueryRow(ctx, query, user.UserRole.String(), user.Email, user.UserName, user.PasswordHash)
	err := row.Scan(&user.ID)
	if err != nil {
		return 0, fmt.Errorf("unable to save user to database: %w", err)
	}
	return user.ID, nil
}

func UsernameExists(ctx context.Context, conn *pgx.Conn, username string) (bool, error) {
	var res bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE username = $1);`
	row := conn.QueryRow(ctx, query, username)
	err := row.Scan(&res)
	if err != nil {
		return res, fmt.Errorf("unable to scan for username: %w", err)
	}
	return res, nil
}

func EmailExists(ctx context.Context, conn *pgx.Conn, email string) (bool, error) {
	var res bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1);`
	row := conn.QueryRow(ctx, query, email)
	err := row.Scan(&res)
	if err != nil {
		return res, fmt.Errorf("unable to scan for email: %w", err)
	}
	return res, nil
}
