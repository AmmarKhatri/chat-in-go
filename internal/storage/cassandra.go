package storage

import (
	"fmt"
	"log"
	"time"

	"github.com/gocql/gocql"
)

type CassandraClient struct {
	session *gocql.Session
}

func NewCassandraClient(hosts string) (*CassandraClient, error) {
	log.Printf("Connecting to Cassandra at: %s", hosts)

	// First, connect without keyspace to create it
	var session *gocql.Session
	var err error

	for i := 0; i < 30; i++ { // Try for 30 seconds
		cluster := gocql.NewCluster(hosts)
		cluster.Consistency = gocql.Quorum
		cluster.Timeout = 10 * time.Second
		cluster.ConnectTimeout = 10 * time.Second

		session, err = cluster.CreateSession()
		if err == nil {
			break
		}

		log.Printf("Failed to connect to Cassandra (attempt %d/30): %v", i+1, err)
		time.Sleep(1 * time.Second)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to Cassandra after 30 attempts: %v", err)
	}

	log.Println("Successfully connected to Cassandra")

	// Create keyspace first
	if err := createKeyspace(session); err != nil {
		session.Close()
		return nil, fmt.Errorf("failed to create keyspace: %v", err)
	}

	// Close the session and reconnect to the keyspace
	session.Close()

	// Now connect with the keyspace
	for i := 0; i < 30; i++ { // Try for 30 seconds
		cluster := gocql.NewCluster(hosts)
		cluster.Keyspace = "chat_system"
		cluster.Consistency = gocql.Quorum
		cluster.Timeout = 10 * time.Second
		cluster.ConnectTimeout = 10 * time.Second

		session, err = cluster.CreateSession()
		if err == nil {
			break
		}

		log.Printf("Failed to connect to keyspace (attempt %d/30): %v", i+1, err)
		time.Sleep(1 * time.Second)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to keyspace after 30 attempts: %v", err)
	}

	log.Println("Successfully connected to chat_system keyspace")
	client := &CassandraClient{session: session}

	// Initialize tables
	if err := client.initializeTables(); err != nil {
		session.Close()
		return nil, fmt.Errorf("failed to initialize tables: %v", err)
	}

	log.Println("Successfully initialized Cassandra schema")
	return client, nil
}

func createKeyspace(session *gocql.Session) error {
	log.Println("Creating keyspace...")

	// Create keyspace if not exists
	keyspaceQuery := `
		CREATE KEYSPACE IF NOT EXISTS chat_system
		WITH REPLICATION = {
			'class': 'SimpleStrategy',
			'replication_factor': 1
		}
	`
	if err := session.Query(keyspaceQuery).Exec(); err != nil {
		return fmt.Errorf("failed to create keyspace: %v", err)
	}

	return nil
}

func (c *CassandraClient) initializeTables() error {
	log.Println("Creating direct_messages table...")

	// Create direct_messages table
	tableQuery := `
		CREATE TABLE IF NOT EXISTS direct_messages (
			id TEXT PRIMARY KEY,
			sender TEXT,
			receiver TEXT,
			message TEXT,
			timestamp TIMESTAMP
		)
	`
	if err := c.session.Query(tableQuery).Exec(); err != nil {
		return fmt.Errorf("failed to create table: %v", err)
	}

	log.Println("Creating indexes...")

	// Create index for querying by sender and receiver
	indexQuery1 := `
		CREATE INDEX IF NOT EXISTS ON direct_messages (sender)
	`
	if err := c.session.Query(indexQuery1).Exec(); err != nil {
		return fmt.Errorf("failed to create sender index: %v", err)
	}

	indexQuery2 := `
		CREATE INDEX IF NOT EXISTS ON direct_messages (receiver)
	`
	if err := c.session.Query(indexQuery2).Exec(); err != nil {
		return fmt.Errorf("failed to create receiver index: %v", err)
	}

	return nil
}

func (c *CassandraClient) GetSession() *gocql.Session {
	return c.session
}

func (c *CassandraClient) Close() {
	if c.session != nil {
		c.session.Close()
	}
}
