package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"chat-server/handlers"
	"chat-server/middleware"
)

func main() {
	// Create hub for WebSocket connections
	hub := handlers.NewHub()
	go hub.Run()

	// Create REST handler
	restHandler := handlers.NewRestHandler(hub)

	// Create Gin router
	router := gin.Default()

	// Apply middleware
	router.Use(middleware.CORS())

	// Serve static files
	router.Static("/static", "./static")

	// API routes
	api := router.Group("/api")
	{
		api.GET("/messages", restHandler.GetMessages)
		api.GET("/users", restHandler.GetUsers)
		api.GET("/health", restHandler.HealthCheck)
	}

	// WebSocket endpoint
	router.GET("/ws", func(c *gin.Context) {
		hub.HandleWebSocket(c.Writer, c.Request)
	})

	// Serve chat client
	router.GET("/", func(c *gin.Context) {
		c.File("./static/index.html")
	})

	// Start server
	port := ":8080"
	log.Printf("Chat server starting on port %s", port)
	log.Printf("Open http://localhost%s in your browser", port)
	
	if err := router.Run(port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}