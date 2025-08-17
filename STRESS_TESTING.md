# WebSocket Chat System Stress Testing Guide

This guide provides multiple ways to stress test your WebSocket chat system to evaluate performance, scalability, and reliability.

## Quick Start

### Option 1: Using Makefile (Recommended)

```bash
# Light load test
make stress-light

# Medium load test  
make stress-medium

# Heavy load test
make stress-heavy

# Extreme load test
make stress-extreme

# Custom parameters
make stress-custom CLIENTS=200 DURATION=120s RATE=3
```

### Option 2: Go-based Stress Test

```bash
cd stress-test
go mod tidy
go build -o websocket-stress .

# Run with custom parameters
./websocket-stress -clients 100 -duration 60s -rate 2 -url ws://localhost:8080/ws
```

### Option 3: Node.js-based Stress Test

```bash
cd stress-test
npm install
node websocket-stress.js --clients 50 --duration 60 --rate 2
```

## Test Scenarios

### 1. Connection Stress Test
**Purpose**: Test how many concurrent connections the server can handle.

```bash
# Test with increasing connection counts
make stress-custom CLIENTS=100 DURATION=30s RATE=0
make stress-custom CLIENTS=500 DURATION=30s RATE=0
make stress-custom CLIENTS=1000 DURATION=30s RATE=0
```

### 2. Message Throughput Test
**Purpose**: Test message processing capacity.

```bash
# High message rate with fewer clients
make stress-custom CLIENTS=50 DURATION=60s RATE=10

# Very high message rate
make stress-custom CLIENTS=100 DURATION=60s RATE=20
```

### 3. Sustained Load Test
**Purpose**: Test system stability over time.

```bash
# Long duration test
make stress-custom CLIENTS=200 DURATION=600s RATE=2
```

### 4. Burst Test
**Purpose**: Test system behavior under sudden load spikes.

```bash
# Short burst with high load
make stress-custom CLIENTS=1000 DURATION=10s RATE=5
```

## Monitoring During Tests

### 1. Monitor Docker Container Resources

```bash
# In a separate terminal
make monitor
```

### 2. Monitor Application Logs

```bash
# In a separate terminal
make logs-app
```

### 3. Monitor Database Performance

```bash
# Check message count
make db-count

# View recent messages
make db-messages

# Monitor Cassandra logs
make logs-db
```

### 4. System Resource Monitoring

```bash
# Monitor system resources
htop

# Monitor network connections
ss -tuln | grep 8080
netstat -an | grep 8080

# Monitor Docker stats
docker stats
```

## Key Metrics to Watch

### Application Metrics
- **Connection Success Rate**: % of clients that successfully connect
- **Message Success Rate**: % of sent messages that are received
- **Average Latency**: Time from send to receive
- **Throughput**: Messages per second
- **Memory Usage**: Application memory consumption
- **CPU Usage**: Application CPU utilization

### Database Metrics
- **Write Latency**: Time to save messages to Cassandra
- **Read Latency**: Time to retrieve message history
- **Connection Pool**: Database connection utilization
- **Disk I/O**: Database storage performance

### System Metrics
- **TCP Connections**: Number of active WebSocket connections
- **Network Bandwidth**: Data transfer rates
- **File Descriptors**: System resource utilization
- **Load Average**: Overall system load

## Expected Performance Baselines

### Lightweight Setup (2 CPU, 4GB RAM)
- **Concurrent Connections**: 1,000-2,000
- **Messages/Second**: 1,000-2,000
- **Average Latency**: <50ms

### Medium Setup (4 CPU, 8GB RAM)
- **Concurrent Connections**: 5,000-10,000
- **Messages/Second**: 5,000-10,000
- **Average Latency**: <30ms

### Production Setup (8+ CPU, 16+ GB RAM)
- **Concurrent Connections**: 20,000+
- **Messages/Second**: 20,000+
- **Average Latency**: <20ms

## Troubleshooting Performance Issues

### High CPU Usage
```bash
# Check for goroutine leaks
curl http://localhost:8080/debug/pprof/goroutine?debug=1

# Monitor Go runtime metrics
go tool pprof http://localhost:8080/debug/pprof/profile
```

### High Memory Usage
```bash
# Check for memory leaks
curl http://localhost:8080/debug/pprof/heap?debug=1

# Force garbage collection
curl http://localhost:8080/debug/pprof/heap?gc=1
```

### Database Performance Issues
```bash
# Check Cassandra performance
docker exec chat-cassandra nodetool status
docker exec chat-cassandra nodetool tpstats

# Monitor query performance
docker exec chat-cassandra nodetool cfstats chat_system.direct_messages
```

### Connection Issues
```bash
# Check connection limits
ulimit -n

# Monitor TCP state
ss -s

# Check for connection timeouts in logs
make logs-app | grep -i timeout
```

## Advanced Testing Scenarios

### 1. Message History Load Test
```bash
# Test history retrieval under load
node -e "
const { WebSocketStressTest } = require('./stress-test/websocket-stress.js');
const test = new WebSocketStressTest({
  clients: 100,
  duration: 60000,
  messageRate: 1,
  includeHistory: true
});
test.run();
"
```

### 2. Gradual Load Increase
```bash
# Gradually increase load
for clients in 10 50 100 200 500; do
  echo "Testing with $clients clients..."
  make stress-custom CLIENTS=$clients DURATION=30s RATE=2
  sleep 10
done
```

### 3. Failover Testing
```bash
# Start stress test, then restart database
make stress-medium &
sleep 30
docker restart chat-cassandra
```

## Performance Optimization Tips

### 1. Cassandra Optimization
- Increase connection pool size
- Optimize consistency level (LOCAL_ONE for better performance)
- Use prepared statements
- Implement message batching

### 2. Go Application Optimization
- Increase GOMAXPROCS
- Tune garbage collector
- Implement connection pooling
- Add message compression

### 3. System Optimization
- Increase file descriptor limits
- Tune TCP parameters
- Use faster storage (SSD)
- Scale horizontally with load balancer

## Continuous Performance Testing

### Integration with CI/CD
```bash
# Add to CI pipeline
if ! make stress-light; then
  echo "Performance regression detected!"
  exit 1
fi
```

### Automated Performance Monitoring
```bash
# Run daily performance tests
0 2 * * * cd /path/to/chat-in-go && make stress-medium > /var/log/performance-$(date +\%Y\%m\%d).log
```

## Results Analysis

After each test, analyze:

1. **Connection patterns**: How quickly clients connect/disconnect
2. **Message patterns**: Distribution of send/receive times
3. **Error patterns**: Types and frequency of errors
4. **Resource patterns**: CPU/memory usage over time
5. **Database patterns**: Query performance and connection usage

This data helps identify bottlenecks and plan for scaling.
