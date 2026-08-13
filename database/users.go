package database

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUsernameAlreadyExists   = errors.New("username already exists")
	ErrEmailAlreadyExists      = errors.New("email already exists")
	ErrInvalidVerificationCode = errors.New("invalid verification code")
	ErrEmailNotVerified        = errors.New("email not verified")
)

type User struct {
	ID           int64
	Username     string
	Email        string
	PasswordHash string
}

func CreateUser(db *sql.DB,
	username string,
	email string,
	password string,
	verificationCodeHash string) error {
	var usernameExists, emailExists bool

	err := db.QueryRow(
		`SELECT EXISTS (SELECT 1 FROM users WHERE LOWER(username) = LOWER($1)),
		        EXISTS (SELECT 1 FROM users WHERE LOWER(email) = LOWER($2))`,
		username,
		email,
	).Scan(&usernameExists, &emailExists)
	if err != nil {
		return err
	}

	if usernameExists {
		return ErrUsernameAlreadyExists
	}

	if emailExists {
		return ErrEmailAlreadyExists
	}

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
	query += " password_hash,"
	query += " email_verification_code_hash,"
	query += " email_verification_expires_at"
	query += ")"
	query += " VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP + INTERVAL '10 minutes')"

	_, err = db.Exec(query, username, email, string(hash), verificationCodeHash)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			switch pqErr.Constraint {
			case "users_username_key", "users_username_lower_key":
				return ErrUsernameAlreadyExists
			case "users_email_key", "users_email_lower_key":
				return ErrEmailAlreadyExists
			}
		}
	}

	return err
}

func VerifyUserEmail(db *sql.DB, email, codeHash string) error {
	result, err := db.Exec(
		`UPDATE users
		 SET email_verified = TRUE,
		     email_verification_code_hash = NULL,
		     email_verification_expires_at = NULL
		 WHERE LOWER(email) = LOWER($1)
		   AND email_verified = FALSE
		   AND email_verification_code_hash = $2
		   AND email_verification_expires_at > CURRENT_TIMESTAMP`,
		email,
		codeHash,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrInvalidVerificationCode
	}

	return nil
}

func DeleteUnverifiedUser(db *sql.DB, email string) error {
	_, err := db.Exec(
		"DELETE FROM users WHERE LOWER(email) = LOWER($1) AND email_verified = FALSE",
		email,
	)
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
	query += " email, "
	query += " password_hash, "
	query += " email_verified "
	query += " FROM users "
	query += " WHERE username = $1 "

	var emailVerified bool
	err := db.QueryRow(query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&emailVerified,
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

	if !emailVerified {
		return &user, ErrEmailNotVerified
	}

	return &user, nil
}
