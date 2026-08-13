package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"net/mail"
	"strings"
	"tsg-chat-backend/config"

	"tsg-chat-backend/database"
	mailservice "tsg-chat-backend/email"
)

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type VerifyEmailRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

func generateVerificationCode() (string, error) {
	number, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", number.Int64()), nil
}

func hashVerificationCode(code string) string {
	hash := sha256.Sum256([]byte(code))
	return fmt.Sprintf("%x", hash)
}

func HandleRegister(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if r.Method != http.MethodPost {
			http.Error(
				w,
				"método não permitido",
				http.StatusMethodNotAllowed,
			)
			return
		}

		var request RegisterRequest

		err := json.NewDecoder(r.Body).Decode(&request)

		if err != nil {
			http.Error(
				w,
				"JSON inválido",
				http.StatusBadRequest,
			)
			return
		}

		username := strings.TrimSpace(request.Username)
		email := strings.TrimSpace(request.Email)

		if username == "" || email == "" || request.Password == "" {
			http.Error(
				w,
				"username, email e password são obrigatórios",
				http.StatusBadRequest,
			)
			return
		}

		if len(username) < config.UsernameMinLength {
			http.Error(
				w,
				fmt.Sprintf("username deve possuir pelo menos %d caracteres", config.UsernameMinLength),
				http.StatusBadRequest,
			)
			return
		}

		if len(request.Password) < config.PasswordMinLength {
			http.Error(
				w,
				fmt.Sprintf("senha deve possuir pelo menos %d caracteres", config.PasswordMinLength),
				http.StatusBadRequest,
			)
			return
		}

		address, err := mail.ParseAddress(email)

		if err != nil {
			http.Error(
				w,
				"email inválido",
				http.StatusBadRequest,
			)
			return
		}

		email = strings.ToLower(address.Address)
		verificationCode, err := generateVerificationCode()
		if err != nil {
			log.Printf("erro gerando código de verificação: %v", err)
			http.Error(w, "não foi possível cadastrar usuário", http.StatusInternalServerError)
			return
		}

		err = database.CreateUser(
			db,
			username,
			email,
			request.Password,
			hashVerificationCode(verificationCode),
		)

		if err != nil {
			switch {
			case errors.Is(err, database.ErrUsernameAlreadyExists):
				http.Error(w, "username já cadastrado", http.StatusConflict)
				return
			case errors.Is(err, database.ErrEmailAlreadyExists):
				http.Error(w, "email já cadastrado", http.StatusConflict)
				return
			}

			log.Printf("erro cadastrando usuário: %v", err)

			http.Error(
				w,
				"não foi possível cadastrar usuário",
				http.StatusInternalServerError,
			)
			return
		}

		if err := mailservice.SendVerificationCode(email, verificationCode); err != nil {
			log.Printf("erro enviando código de verificação: %v", err)
			if deleteErr := database.DeleteUnverifiedUser(db, email); deleteErr != nil {
				log.Printf("erro removendo cadastro não verificado: %v", deleteErr)
			}
			http.Error(w, "não foi possível enviar o código de verificação", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		_ = json.NewEncoder(w).Encode(map[string]string{
			"message": "código de verificação enviado",
		})
	}
}

func HandleVerifyEmail(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
			return
		}

		var request VerifyEmailRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "JSON inválido", http.StatusBadRequest)
			return
		}

		email := strings.ToLower(strings.TrimSpace(request.Email))
		code := strings.TrimSpace(request.Code)
		if email == "" || len(code) != config.EmailVerificationCodeLength {
			http.Error(
				w,
				fmt.Sprintf("email e código de %d dígitos são obrigatórios", config.EmailVerificationCodeLength),
				http.StatusBadRequest)
			return
		}

		err := database.VerifyUserEmail(db, email, hashVerificationCode(code))
		if errors.Is(err, database.ErrInvalidVerificationCode) {
			http.Error(w, "código inválido ou expirado", http.StatusBadRequest)
			return
		}
		if err != nil {
			log.Printf("erro verificando email: %v", err)
			http.Error(w, "não foi possível verificar o email", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"message": "email verificado com sucesso"})
	}
}
