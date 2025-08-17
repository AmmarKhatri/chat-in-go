package main

import (
	"flag"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type WSMessage struct {
	Type     string `json:"type"`
	Sender   string `json:"sender,omitempty"`
	Receiver string `json:"receiver,omitempty"`
	Message  string `json:"message,omitempty"`
	UserID   string `json:"user_id,omitempty"`
}

type TestClient struct {
	conn   *websocket.Conn
	userID string
	sent   int
	recv   int
}

type StressTestConfig struct {
	URL         string
	Clients     int
	Duration    time.Duration
	MessageRate int // messages per second per client
}

func (c *TestClient) connect(url string) error {
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		return err
	}
	c.conn = conn

	// Send identification
	identifyMsg := WSMessage{
		Type:   "identify",
		UserID: c.userID,
	}

	if err := c.conn.WriteJSON(identifyMsg); err != nil {
		return err
	}

	return nil
}

func (c *TestClient) startReceiver(wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		var msg WSMessage
		err := c.conn.ReadJSON(&msg)
		if err != nil {
			return
		}
		c.recv++
	}
}

func (c *TestClient) sendMessages(targetUser string, rate int, duration time.Duration, wg *sync.WaitGroup) {
	defer wg.Done()

	ticker := time.NewTicker(time.Second / time.Duration(rate))
	defer ticker.Stop()

	endTime := time.Now().Add(duration)
	messageCount := 0

	for time.Now().Before(endTime) {
		select {
		case <-ticker.C:
			messageCount++
			msg := WSMessage{
				Type:     "message",
				Receiver: targetUser,
				Message:  fmt.Sprintf("Stress test message #%d from %s", messageCount, c.userID),
			}

			if err := c.conn.WriteJSON(msg); err != nil {
				log.Printf("Error sending message from %s: %v", c.userID, err)
				return
			}
			c.sent++
		}
	}
}

func (c *TestClient) close() {
	if c.conn != nil {
		c.conn.Close()
	}
}

func runStressTest(config StressTestConfig) {
	log.Printf("Starting stress test with %d clients for %v", config.Clients, config.Duration)

	clients := make([]*TestClient, config.Clients)
	var wg sync.WaitGroup

	// Create and connect clients
	for i := 0; i < config.Clients; i++ {
		client := &TestClient{
			userID: fmt.Sprintf("user%d", i),
		}

		if err := client.connect(config.URL); err != nil {
			log.Printf("Failed to connect client %s: %v", client.userID, err)
			continue
		}

		clients[i] = client

		// Start receiver goroutine
		wg.Add(1)
		go client.startReceiver(&wg)

		// Small delay between connections
		time.Sleep(10 * time.Millisecond)
	}

	log.Printf("Connected %d clients", len(clients))

	// Start sending messages
	for i, client := range clients {
		if client == nil {
			continue
		}

		// Each client sends to the next client (circular)
		targetIndex := (i + 1) % len(clients)
		targetUser := fmt.Sprintf("user%d", targetIndex)

		wg.Add(1)
		go client.sendMessages(targetUser, config.MessageRate, config.Duration, &wg)
	}

	// Wait for test to complete
	time.Sleep(config.Duration + 5*time.Second)

	// Collect statistics
	totalSent := 0
	totalRecv := 0

	for _, client := range clients {
		if client != nil {
			totalSent += client.sent
			totalRecv += client.recv
			client.close()
		}
	}

	log.Printf("Stress test completed:")
	log.Printf("Total messages sent: %d", totalSent)
	log.Printf("Total messages received: %d", totalRecv)
	log.Printf("Message rate: %.2f msg/sec", float64(totalSent)/config.Duration.Seconds())
	log.Printf("Success rate: %.2f%%", float64(totalRecv)/float64(totalSent)*100)
}

func main() {
	var (
		url         = flag.String("url", "ws://localhost:8080/ws", "WebSocket URL")
		clients     = flag.Int("clients", 10, "Number of concurrent clients")
		duration    = flag.Duration("duration", 30*time.Second, "Test duration")
		messageRate = flag.Int("rate", 1, "Messages per second per client")
	)
	flag.Parse()

	config := StressTestConfig{
		URL:         *url,
		Clients:     *clients,
		Duration:    *duration,
		MessageRate: *messageRate,
	}

	runStressTest(config)
}
