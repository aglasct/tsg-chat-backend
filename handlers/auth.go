package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"net/mail"
	"strings"

	"tsg-chat-backend/database"
)

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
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

		if len(username) < 3 {
			http.Error(
				w,
				"username deve possuir pelo menos 3 caracteres",
				http.StatusBadRequest,
			)
			return
		}

		if len(request.Password) < 6 {
			http.Error(
				w,
				"senha deve possuir pelo menos 6 caracteres",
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

		err = database.CreateUser(
			db,
			username,
			email,
			request.Password,
		)

		if err != nil {
			log.Printf("erro cadastrando usuário: %v", err)

			http.Error(
				w,
				"não foi possível cadastrar usuário",
				http.StatusInternalServerError,
			)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		_ = json.NewEncoder(w).Encode(map[string]string{
			"message": "usuário cadastrado com sucesso",
		})
	}
}
