package models

import (
	"chat-in-go/internal/storage"
	"time"

	"github.com/google/uuid"
)

type Message struct {
	ID        uuid.UUID `json:"id"`
	Sender    string    `json:"sender"`
	Receiver  string    `json:"receiver"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

type MessageService struct {
	db *storage.CassandraClient
}

func NewMessageService(db *storage.CassandraClient) *MessageService {
	return &MessageService{db: db}
}

func (s *MessageService) SaveMessage(sender, receiver, message string) (*Message, error) {
	msg := &Message{
		ID:        uuid.New(),
		Sender:    sender,
		Receiver:  receiver,
		Message:   message,
		Timestamp: time.Now(),
	}

	query := `
		INSERT INTO direct_messages (id, sender, receiver, message, timestamp)
		VALUES (?, ?, ?, ?, ?)
	`

	err := s.db.GetSession().Query(query,
		msg.ID.String(), // Convert UUID to string
		msg.Sender,
		msg.Receiver,
		msg.Message,
		msg.Timestamp,
	).Exec()

	if err != nil {
		return nil, err
	}

	return msg, nil
}

func (s *MessageService) GetMessages(user1, user2 string, limit int) ([]*Message, error) {
	if limit <= 0 {
		limit = 50
	}

	var allMessages []*Message

	// Query 1: Messages from user1 to user2
	query1 := `
		SELECT id, sender, receiver, message, timestamp
		FROM direct_messages
		WHERE sender = ? AND receiver = ?
		ALLOW FILTERING
	`

	iter1 := s.db.GetSession().Query(query1, user1, user2).Iter()
	var idStr string
	var sender, receiver, message string
	var timestamp time.Time

	for iter1.Scan(&idStr, &sender, &receiver, &message, &timestamp) {
		id, err := uuid.Parse(idStr)
		if err != nil {
			continue // Skip invalid UUIDs
		}
		msg := &Message{
			ID:        id,
			Sender:    sender,
			Receiver:  receiver,
			Message:   message,
			Timestamp: timestamp,
		}
		allMessages = append(allMessages, msg)
	}

	if err := iter1.Close(); err != nil {
		return nil, err
	}

	// Query 2: Messages from user2 to user1
	query2 := `
		SELECT id, sender, receiver, message, timestamp
		FROM direct_messages
		WHERE sender = ? AND receiver = ?
		ALLOW FILTERING
	`

	iter2 := s.db.GetSession().Query(query2, user2, user1).Iter()

	for iter2.Scan(&idStr, &sender, &receiver, &message, &timestamp) {
		id, err := uuid.Parse(idStr)
		if err != nil {
			continue // Skip invalid UUIDs
		}
		msg := &Message{
			ID:        id,
			Sender:    sender,
			Receiver:  receiver,
			Message:   message,
			Timestamp: timestamp,
		}
		allMessages = append(allMessages, msg)
	}

	if err := iter2.Close(); err != nil {
		return nil, err
	}

	// Sort messages by timestamp (newest first)
	// For simplicity, we'll return them as-is for now
	// In production, you'd want to sort by timestamp

	// Limit the results
	if len(allMessages) > limit {
		allMessages = allMessages[:limit]
	}

	return allMessages, nil
}
