package handlers

import (
	"log"
	"time"

	"tsg-chat-backend/models"

	"github.com/gorilla/websocket"
)

func HandleMessages(
	conn *websocket.Conn,
	username string,
	location *time.Location,
	broadcast func(models.OutgoingMessage),
	handleRealtime func(models.IncomingMessage) bool,
) {
	for {
		var incoming models.IncomingMessage

		if err := conn.ReadJSON(&incoming); err != nil {
			log.Printf("usuário desconectado: %s", username)
			break
		}

		if handleRealtime != nil && handleRealtime(incoming) {
			continue
		}

		switch incoming.Type {

		case "message":
			handleMessage(
				incoming,
				username,
				location,
				broadcast,
			)

		default:
			log.Printf(
				"tipo desconhecido de %s: %s",
				username,
				incoming.Type,
			)
		}
	}
}

func handleMessage(
	incoming models.IncomingMessage,
	username string,
	location *time.Location,
	broadcast func(models.OutgoingMessage),
) {
	if incoming.Text == "" {
		return
	}

	message := models.OutgoingMessage{
		Type:   "message",
		Author: username,
		Text:   incoming.Text,
		Time:   time.Now().In(location).Format("15:04"),
	}

	broadcast(message)

	log.Printf(
		"OutgoingMessage: Type: message | Author: %s | Text: %s | Time: %s",
		username,
		incoming.Text,
		message.Time,
	)
}
