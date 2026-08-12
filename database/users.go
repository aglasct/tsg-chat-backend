package database

import (
	"database/sql"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID           int64
	Username     string
	PasswordHash string
}

func CreateUser(db *sql.DB,
				username string,
				email string,
				password string) error {

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return err
	}

	query := "INSERT INTO USERS ("
	query += " username,"
	query += " email,"
	query += " password_hash"
	query += ")"
	query += " VALUES ($1, $2, $3)" 

	_, err = db.Exec(query, username, email, string(hash))

	return err
}

func AuthenticateUser(
	db *sql.DB,
	username string,
	password string,
) (*User, error) {

	var user User

	query := "SELECT id, "
	query += " username, "
	query += " password_hash "
	query += " FROM users "
	query += " WHERE username = $1 "

	err := db.QueryRow(query, username,
	).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("invalid credentials")
	}

	if err != nil {
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)

	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	return &user, nil
}