package main

import (
	"chat-in-go/internal/handlers"
	"chat-in-go/internal/models"
	"chat-in-go/internal/storage"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Cassandra connection
	cassandraHosts := os.Getenv("CASSANDRA_HOSTS")
	if cassandraHosts == "" {
		cassandraHosts = "cassandra:9042"
	}

	db, err := storage.NewCassandraClient(cassandraHosts)
	if err != nil {
		log.Fatal("Failed to connect to Cassandra:", err)
	}
	defer db.Close()

	// Initialize message service
	messageService := models.NewMessageService(db)

	// Initialize WebSocket hub
	hub := handlers.NewHub()
	go hub.Run()

	// Initialize Gin router
	r := gin.Default()

	// CORS middleware for WebSocket connections
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	// WebSocket endpoint
	r.GET("/ws", func(c *gin.Context) {
		handlers.HandleWebSocket(hub, messageService, c.Writer, c.Request)
	})

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
