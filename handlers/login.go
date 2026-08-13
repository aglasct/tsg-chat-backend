package handlers

import (
	"database/sql"
	"errors"
	"log"

	"tsg-chat-backend/database"
	"tsg-chat-backend/models"

	"github.com/gorilla/websocket"
)

func HandleLogin(
	db *sql.DB,
	conn *websocket.Conn,
) (*database.User, bool) {

	var login models.IncomingMessage

	if err := conn.ReadJSON(&login); err != nil {
		log.Printf("erro lendo login: %v", err)
		return nil, false
	}

	if login.Type != "login" ||
		login.Username == "" ||
		login.Password == "" {

		_ = conn.WriteJSON(models.OutgoingMessage{
			Type: "error",
			Text: "login inválido",
		})

		return nil, false
	}

	user, err := database.AuthenticateUser(
		db,
		login.Username,
		login.Password,
	)

	if err != nil {
		log.Printf("login inválido para usuário %s", login.Username)
		message := "usuário ou senha inválidos"
		if errors.Is(err, database.ErrEmailNotVerified) {
			_ = conn.WriteJSON(models.OutgoingMessage{
				Type:  "email_verification_required",
				Text:  "confirme seu email antes de entrar",
				Email: user.Email,
			})
			return nil, false
		}

		_ = conn.WriteJSON(models.OutgoingMessage{
			Type: "error",
			Text: message,
		})

		return nil, false
	}

	return user, true
}
