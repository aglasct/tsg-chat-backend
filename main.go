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
	writeMu    sync.Mutex
}

func (c *Client) send(message models.OutgoingMessage) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return c.connection.WriteJSON(message)
}

type Hub struct {
	clients  map[*Client]bool
	mu       sync.Mutex
	streamer *Client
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
	delete(h.clients, client)
	wasStreamer := h.streamer == client
	if wasStreamer {
		h.streamer = nil
	}
	streamer := h.streamer
	h.mu.Unlock()

	if wasStreamer {
		h.broadcast(models.OutgoingMessage{Type: "stream_stopped"})
	} else if streamer != nil && client.username != "" {
		_ = streamer.send(models.OutgoingMessage{Type: "viewer_leave", From: client.username})
	}
}

func (h *Hub) broadcast(message models.OutgoingMessage) {
	h.mu.Lock()
	clients := make([]*Client, 0, len(h.clients))
	for client := range h.clients {
		clients = append(clients, client)
	}
	h.mu.Unlock()

	for _, client := range clients {
		if err := client.send(message); err != nil {
			log.Printf("erro enviando para %s: %v", client.username, err)
		}
	}
}

func (h *Hub) find(username string) *Client {
	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients {
		if client.username == username {
			return client
		}
	}
	return nil
}

func (h *Hub) handleRealtime(sender *Client, incoming models.IncomingMessage) bool {
	switch incoming.Type {
	case "stream_start":
		h.mu.Lock()
		if h.streamer != nil && h.streamer != sender {
			h.mu.Unlock()
			_ = sender.send(models.OutgoingMessage{Type: "error", Text: "já existe uma transmissão ativa"})
			return true
		}
		h.streamer = sender
		h.mu.Unlock()
		h.broadcast(models.OutgoingMessage{Type: "stream_started", Author: sender.username})
		return true

	case "stream_stop":
		h.mu.Lock()
		isStreamer := h.streamer == sender
		if isStreamer {
			h.streamer = nil
		}
		h.mu.Unlock()
		if isStreamer {
			h.broadcast(models.OutgoingMessage{Type: "stream_stopped"})
		}
		return true

	case "stream_watch":
		h.mu.Lock()
		streamer := h.streamer
		h.mu.Unlock()
		if streamer == nil {
			_ = sender.send(models.OutgoingMessage{Type: "stream_unavailable"})
		} else if streamer == sender {
			_ = sender.send(models.OutgoingMessage{Type: "stream_started", Author: sender.username})
		} else {
			_ = sender.send(models.OutgoingMessage{Type: "stream_started", Author: streamer.username})
			_ = streamer.send(models.OutgoingMessage{Type: "viewer_join", From: sender.username})
		}
		return true

	case "viewer_leave":
		h.mu.Lock()
		streamer := h.streamer
		h.mu.Unlock()
		if streamer != nil && streamer != sender {
			_ = streamer.send(models.OutgoingMessage{Type: "viewer_leave", From: sender.username})
		}
		return true

	case "webrtc_offer", "webrtc_answer", "ice_candidate":
		if incoming.Target == "" || len(incoming.Signal) == 0 || len(incoming.Signal) > 64*1024 {
			_ = sender.send(models.OutgoingMessage{Type: "error", Text: "sinal WebRTC inválido"})
			return true
		}
		target := h.find(incoming.Target)
		if target == nil {
			return true
		}
		h.mu.Lock()
		streamer := h.streamer
		h.mu.Unlock()
		if streamer == nil || (sender != streamer && target != streamer) {
			_ = sender.send(models.OutgoingMessage{Type: "error", Text: "sinalização não autorizada"})
			return true
		}
		_ = target.send(models.OutgoingMessage{
			Type: incoming.Type, From: sender.username, Target: target.username, Signal: incoming.Signal,
		})
		return true
	}
	return false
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
			log.Printf("OutgoingMessage: %s saiu do chat", client.username)
		}
	}()

	log.Printf("nova conexão: %s", r.RemoteAddr)

	// A primeira mensagem esperada é o login
	user, ok := handlers.HandleLogin(db, conn)
	if !ok {
		return
	}

	if !hub.addIfUserOffline(client, user.ID, user.Username) {
		_ = client.send(models.OutgoingMessage{
			Type: "error",
			Text: "este usuário já está logado",
		})
		return
	}

	_ = client.send(models.OutgoingMessage{
		Type: "login_success",
	})

	log.Printf("usuário conectado: %s", client.username)

	hub.sendUsers()

	hub.broadcast(models.OutgoingMessage{
		Type: "system",
		Text: client.username + " entrou no chat",
	})
	log.Printf("OutgoingMessage: %s entrou no chat", client.username)

	handlers.HandleMessages(
		conn,
		client.username,
		location,
		hub.broadcast,
		func(incoming models.IncomingMessage) bool {
			return hub.handleRealtime(client, incoming)
		},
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
