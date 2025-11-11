package handlers

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"chat-server/models"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

type Hub struct {
	clients    map[*websocket.Conn]*models.User
	broadcast  chan models.Message
	register   chan *Client
	unregister chan *Client
	mutex      sync.RWMutex
	history    []models.Message
}

type Client struct {
	hub  *Hub
	conn *websocket.Conn
	user *models.User
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*websocket.Conn]*models.User),
		broadcast:  make(chan models.Message),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		history:    make([]models.Message, 0),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mutex.Lock()
			h.clients[client.conn] = client.user
			h.mutex.Unlock()

			// Send join notification
			joinMsg := models.Message{
				ID:        generateID(),
				Username:  "System",
				Content:   client.user.Username + " joined the chat",
				Timestamp: time.Now(),
				Type:      "join",
			}
			h.broadcast <- joinMsg

		case client := <-h.unregister:
			h.mutex.Lock()
			if _, ok := h.clients[client.conn]; ok {
				delete(h.clients, client.conn)
				close(client.conn)
			}
			h.mutex.Unlock()

			// Send leave notification
			leaveMsg := models.Message{
				ID:        generateID(),
				Username:  "System",
				Content:   client.user.Username + " left the chat",
				Timestamp: time.Now(),
				Type:      "leave",
			}
			h.broadcast <- leaveMsg

		case message := <-h.broadcast:
			h.mutex.Lock()
			h.history = append(h.history, message)
			// Keep only last 100 messages
			if len(h.history) > 100 {
				h.history = h.history[len(h.history)-100:]
			}
			h.mutex.Unlock()

			// Broadcast to all clients
			for client := range h.clients {
				err := client.WriteJSON(message)
				if err != nil {
					client.Close()
					delete(h.clients, client)
				}
			}
		}
	}
}

func (h *Hub) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	// Get username from query parameter
	username := r.URL.Query().Get("username")
	if username == "" {
		username = "Anonymous"
	}

	user := &models.User{
		ID:       generateID(),
		Username: username,
		Conn:     conn,
	}

	client := &Client{
		hub:  h,
		conn: conn,
		user: user,
	}

	h.register <- client

	go client.readPump()
	go client.writePump()
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		_, messageBytes, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		var msg models.Message
		if err := json.Unmarshal(messageBytes, &msg); err != nil {
			log.Printf("JSON unmarshal error: %v", err)
			continue
		}

		msg.ID = generateID()
		msg.Username = c.user.Username
		msg.Timestamp = time.Now()
		msg.Type = "message"

		c.hub.broadcast <- msg
	}
}

func (c *Client) writePump() {
	defer c.conn.Close()
}

func generateID() string {
	return fmt.Sprintf("%d-%s", time.Now().Unix(), randomString(6))
}

func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	rand.Read(b)
	for i := range b {
		b[i] = charset[int(b[i])%len(charset)]
	}
	return string(b)
}