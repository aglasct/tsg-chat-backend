package handlers

import (
	"database/sql"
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

		_ = conn.WriteJSON(models.OutgoingMessage{
			Type: "error",
			Text: "usuário ou senha inválidos",
		})

		return nil, false
	}

	_ = conn.WriteJSON(models.OutgoingMessage{
		Type: "login_success",
	})

	return user, true
}