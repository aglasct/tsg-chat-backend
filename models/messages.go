package models

type IncomingMessage struct {
	Type     string `json:"type"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	Text     string `json:"text,omitempty"`
}

type OutgoingMessage struct {
	Type   string   `json:"type"`
	Author string   `json:"author,omitempty"`
	Email  string   `json:"email,omitempty"`
	Text   string   `json:"text,omitempty"`
	Time   string   `json:"time,omitempty"`
	Users  []string `json:"users,omitempty"`
}
