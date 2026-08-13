package main

import (
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"database/sql"
	"tsg-chat-backend/database"
	"tsg-chat-backend/handlers"
	"tsg-chat-backend/models"

	"github.com/gorilla/websocket"
	"github.com/joho/godotenv"
)

var location *time.Location

var db *sql.DB

type Client struct {
	connection *websocket.Conn
	userID     int64
	username   string
}

type Hub struct {
	clients map[*Client]bool
	mu      sync.Mutex
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		return origin == "http://localhost:5173" || origin == "https://tsg-chat.com" || origin == "https://tsg-chat.pages.dev"
	},
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[*Client]bool),
	}
}

func (h *Hub) addIfUserOffline(client *Client, userID int64, username string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	for connectedClient := range h.clients {
		if connectedClient.userID == userID {
			return false
		}
	}

	client.userID = userID
	client.username = username
	h.clients[client] = true
	return true
}

func (h *Hub) remove(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, client)
}

func (h *Hub) broadcast(message models.OutgoingMessage) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for client := range h.clients {
		if err := client.connection.WriteJSON(message); err != nil {
			log.Printf("erro enviando para %s: %v", client.username, err)
		}
	}
}

func (h *Hub) users() []string {
	h.mu.Lock()
	defer h.mu.Unlock()

	users := make([]string, 0, len(h.clients))
	for client := range h.clients {
		if client.username != "" {
			users = append(users, client.username)
		}
	}

	return users
}

func (h *Hub) sendUsers() {
	h.broadcast(models.OutgoingMessage{
		Type:  "users",
		Users: h.users(),
	})
}

func handleWebSocket(hub *Hub, w http.ResponseWriter, r *http.Request) {

	conn, err := upgrader.Upgrade(w, r, nil)

	if err != nil {
		log.Printf("erro no upgrade: %v", err)
		return
	}

	client := &Client{
		connection: conn,
	}

	defer func() {
		hub.remove(client)
		conn.Close()

		if client.username != "" {
			hub.sendUsers()

			hub.broadcast(models.OutgoingMessage{
				Type: "system",
				Text: client.username + " saiu do chat",
			})
			log.Printf("OutgoingMessage: " + client.username + " saiu do chat")
		}
	}()

	log.Printf("nova conexão: %s", r.RemoteAddr)

	// A primeira mensagem esperada é o login
	user, ok := handlers.HandleLogin(db, conn)
	if !ok {
		return
	}

	if !hub.addIfUserOffline(client, user.ID, user.Username) {
		_ = conn.WriteJSON(models.OutgoingMessage{
			Type: "error",
			Text: "este usuário já está logado",
		})
		return
	}

	_ = conn.WriteJSON(models.OutgoingMessage{
		Type: "login_success",
	})

	log.Printf("usuário conectado: %s", client.username)

	hub.sendUsers()

	hub.broadcast(models.OutgoingMessage{
		Type: "system",
		Text: client.username + " entrou no chat",
	})
	log.Printf("OutgoingMessage: " + client.username + " entrou no chat")

	handlers.HandleMessages(
		conn,
		client.username,
		location,
		hub.broadcast,
	)
}

func main() {
	var err error

	err = godotenv.Load()
	if err != nil {
		log.Fatal("erro carregando .env: %w", err)
	}

	db, err = database.Connect()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	location, err = time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/register", handlers.HandleRegister(db))
	http.HandleFunc("/verify-email", handlers.HandleVerifyEmail(db))

	hub := NewHub()

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handleWebSocket(hub, w, r)
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("TsgChat WebSocket Server"))
	})

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	addr := "127.0.0.1:" + port

	log.Printf("Servidor rodando na porta %s", port)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}

}
