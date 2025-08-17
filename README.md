# Chat System in Go

A WebSocket-based chat service built with Go (Gin framework) and Cassandra for data persistence.

## Features

- Real-time WebSocket communication
- Direct messaging between users
- Message persistence in Cassandra
- Docker containerization
- Simple and straightforward architecture

## Quick Start

1. Clone the repository
2. Run with Docker Compose:

```bash
docker-compose up --build
```

The application will be available at `http://localhost:8080`

## API Endpoints

- `GET /ws` - WebSocket endpoint for chat connections
- `GET /health` - Health check endpoint

## WebSocket Protocol

### Connect and Identify
```json
{
  "type": "identify",
  "user_id": "your_user_id"
}
```

### Send Message
```json
{
  "type": "message",
  "receiver": "recipient_user_id",
  "message": "Hello, world!"
}
```

### Get Message History
```json
{
  "type": "get_history",
  "receiver": "other_user_id"
}
```

## Database Schema

The Cassandra table structure:

```sql
CREATE TABLE direct_messages (
    id UUID PRIMARY KEY,
    sender TEXT,
    receiver TEXT,
    message TEXT,
    timestamp TIMESTAMP
);
```

## Environment Variables

- `PORT` - Application port (default: 8080)
- `CASSANDRA_HOSTS` - Cassandra connection string (default: localhost:9042)

## Development

To run locally without Docker:

1. Start Cassandra
2. Set environment variables
3. Run the application:

```bash
go run main.go
```
