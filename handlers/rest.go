package handlers

import (
	"net/http"
	"chat-server/models"
	"github.com/gin-gonic/gin"
)

type RestHandler struct {
	hub *Hub
}

func NewRestHandler(hub *Hub) *RestHandler {
	return &RestHandler{hub: hub}
}

func (h *RestHandler) GetMessages(c *gin.Context) {
	h.hub.mutex.RLock()
	messages := make([]models.Message, len(h.hub.history))
	copy(messages, h.hub.history)
	h.hub.mutex.RUnlock()

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   messages,
	})
}

func (h *RestHandler) GetUsers(c *gin.Context) {
	h.hub.mutex.RLock()
	users := make([]models.User, 0, len(h.hub.clients))
	for _, user := range h.hub.clients {
		users = append(users, *user)
	}
	h.hub.mutex.RUnlock()

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   users,
	})
}

func (h *RestHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"message": "Chat server is running",
	})
}