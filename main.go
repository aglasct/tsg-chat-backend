package main

import (
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var location *time.Location

type Client struct {
	connection *websocket.Conn
	username   string
}

type IncomingMessage struct {
	Type     string `json:"type"`
	Username string `json:"username,omitempty"`
	Text     string `json:"text,omitempty"`
}

type OutgoingMessage struct {
	Type     string   `json:"type"`
	Author   string   `json:"author,omitempty"`
	Text     string   `json:"text,omitempty"`
	Time     string   `json:"time,omitempty"`
	Users    []string `json:"users,omitempty"`
}

type Hub struct {
	clients map[*Client]bool
	mu      sync.Mutex
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// Apenas para desenvolvimento.
		// Em produção, valide o Origin explicitamente.
		return true
	},
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[*Client]bool),
	}
}

func (h *Hub) add(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[client] = true
}

func (h *Hub) remove(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, client)
}

func (h *Hub) broadcast(message OutgoingMessage) {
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
	h.broadcast(OutgoingMessage{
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
	defer conn.Close()

	client := &Client{connection: conn}
	hub.add(client)
	defer hub.remove(client)

	log.Printf("nova conexão: %s", r.RemoteAddr)

	// A primeira mensagem esperada é o login
	var login IncomingMessage
	if err := conn.ReadJSON(&login); err != nil {
		log.Printf("erro lendo login: %v", err)
		return
	}

	if login.Type != "login" || login.Username == "" {
		_ = conn.WriteJSON(OutgoingMessage{
			Type: "error",
			Text: "login inválido",
		})
		return
	}

	client.username = login.Username

	log.Printf("usuário conectado: %s", client.username)

	hub.sendUsers()

	hub.broadcast(OutgoingMessage{
		Type: "system",
		Text: client.username + " entrou no chat",
	})
	log.Printf("OutgoingMessage: " + client.username + " entrou no chat")

	for {
		var incoming IncomingMessage

		if err := conn.ReadJSON(&incoming); err != nil {
			log.Printf("usuário desconectado: %s", client.username)
			break
		}

		switch incoming.Type {
		case "message":
			if incoming.Text == "" {
				continue
			}

			hub.broadcast(OutgoingMessage{
				Type:   "message",
				Author: client.username,
				Text:   incoming.Text,
				Time:   time.Now().In(location).Format("15:04"),
			})
			log.Printf("OutgoingMessage: Type: message" +
				" | Author: " + client.username +
				" | Text: " + incoming.Text +
				" | Time: " + time.Now().In(location).Format("15:04"))

		default:
			log.Printf("tipo desconhecido de %s: %s", client.username, incoming.Type)
		}
	}

	hub.sendUsers()

	if client.username != "" {
		hub.broadcast(OutgoingMessage{
			Type: "system",
			Text: client.username + " saiu do chat",
		})
		log.Printf("OutgoingMessage: " + client.username + " saiu do chat")
	}
}

func main() {
	var err error

	location, err = time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		log.Fatal(err)
	}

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

	addr := ":" + port

	log.Printf("Servidor rodando na porta %s", port)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}

}
