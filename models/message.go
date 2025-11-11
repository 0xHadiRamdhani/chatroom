package models

import (
	"time"
)

type Message struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"` // "message", "join", "leave"
}

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Conn     interface{} `json:"-"` // WebSocket connection (will be set later)
}