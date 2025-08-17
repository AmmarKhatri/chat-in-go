# Running the Chat System

## Quick Start

1. **Start the system:**
   ```bash
   docker-compose up --build
   ```

2. **Test the WebSocket connection:**
   - Open `test-client.html` in two different browser tabs
   - In the first tab, use User ID: `user1`
   - In the second tab, use User ID: `user2`
   - Connect both clients
   - Send messages between them

## System Architecture

- **Go Application:** WebSocket server with Gin framework
- **Cassandra:** Message persistence database
- **Docker:** Containerized deployment

## API Usage

### WebSocket Connection
Connect to: `ws://localhost:8080/ws`

### Message Types

**1. Identify User:**
```json
{
  "type": "identify",
  "user_id": "your_username"
}
```

**2. Send Message:**
```json
{
  "type": "message",
  "receiver": "recipient_username",
  "message": "Hello!"
}
```

**3. Get Message History:**
```json
{
  "type": "get_history",
  "receiver": "other_username"
}
```

## Database Schema

```sql
CREATE TABLE direct_messages (
    id UUID PRIMARY KEY,
    sender TEXT,
    receiver TEXT,
    message TEXT,
    timestamp TIMESTAMP
);
```

## Health Check

Visit: `http://localhost:8080/health`

## Stopping the System

```bash
docker-compose down
```

## Development

To modify the code:
1. Edit Go files
2. Rebuild: `docker-compose up --build`
