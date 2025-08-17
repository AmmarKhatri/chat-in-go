package handlers

import (
	"chat-in-go/internal/models"
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow connections from any origin
	},
}

type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	send   chan []byte
	userID string
}

type Hub struct {
	clients     map[*Client]bool
	broadcast   chan []byte
	register    chan *Client
	unregister  chan *Client
	userClients map[string]*Client // Map user IDs to their clients
}

type WSMessage struct {
	Type     string `json:"type"`
	Sender   string `json:"sender,omitempty"`
	Receiver string `json:"receiver,omitempty"`
	Message  string `json:"message,omitempty"`
	UserID   string `json:"user_id,omitempty"`
}

func NewHub() *Hub {
	return &Hub{
		clients:     make(map[*Client]bool),
		broadcast:   make(chan []byte),
		register:    make(chan *Client),
		unregister:  make(chan *Client),
		userClients: make(map[string]*Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			h.userClients[client.userID] = client
			log.Printf("Client %s connected", client.userID)

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				delete(h.userClients, client.userID)
				close(client.send)
				log.Printf("Client %s disconnected", client.userID)
			}

		case message := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
					delete(h.userClients, client.userID)
				}
			}
		}
	}
}

func (h *Hub) SendToUser(userID string, message []byte) {
	if client, exists := h.userClients[userID]; exists {
		select {
		case client.send <- message:
		default:
			close(client.send)
			delete(h.clients, client)
			delete(h.userClients, userID)
		}
	}
}

func HandleWebSocket(hub *Hub, messageService *models.MessageService, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}

	client := &Client{
		hub:    hub,
		conn:   conn,
		send:   make(chan []byte, 256),
		userID: "", // Will be set when user sends identification message
	}

	// Start goroutines for reading and writing
	go client.writePump()
	go client.readPump(messageService)
}

func (c *Client) readPump(messageService *models.MessageService) {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		_, messageBytes, err := c.conn.ReadMessage()
		if err != nil {
			log.Println("WebSocket read error:", err)
			break
		}

		var wsMessage WSMessage
		if err := json.Unmarshal(messageBytes, &wsMessage); err != nil {
			log.Println("JSON unmarshal error:", err)
			continue
		}

		switch wsMessage.Type {
		case "identify":
			// User identification
			c.userID = wsMessage.UserID
			c.hub.register <- c

		case "message":
			// Direct message
			if c.userID == "" {
				log.Println("Client not identified")
				continue
			}

			// Save message to database
			savedMessage, err := messageService.SaveMessage(c.userID, wsMessage.Receiver, wsMessage.Message)
			if err != nil {
				log.Println("Error saving message:", err)
				continue
			}

			// Create response message
			response := WSMessage{
				Type:     "message",
				Sender:   savedMessage.Sender,
				Receiver: savedMessage.Receiver,
				Message:  savedMessage.Message,
			}

			responseBytes, err := json.Marshal(response)
			if err != nil {
				log.Println("JSON marshal error:", err)
				continue
			}

			// Send to receiver if online
			c.hub.SendToUser(wsMessage.Receiver, responseBytes)

			// Send back to sender as confirmation
			c.hub.SendToUser(c.userID, responseBytes)

		case "get_history":
			// Get message history
			if c.userID == "" {
				log.Println("Client not identified")
				continue
			}

			messages, err := messageService.GetMessages(c.userID, wsMessage.Receiver, 50)
			if err != nil {
				log.Println("Error getting messages:", err)
				continue
			}

			response := map[string]interface{}{
				"type":     "history",
				"messages": messages,
			}

			responseBytes, err := json.Marshal(response)
			if err != nil {
				log.Println("JSON marshal error:", err)
				continue
			}

			c.hub.SendToUser(c.userID, responseBytes)
		}
	}
}

func (c *Client) writePump() {
	defer c.conn.Close()

	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			c.conn.WriteMessage(websocket.TextMessage, message)
		}
	}
}
