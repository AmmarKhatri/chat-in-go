const WebSocket = require('ws');
const { performance } = require('perf_hooks');

class StressTestClient {
    constructor(userId, targetUrl) {
        this.userId = userId;
        this.targetUrl = targetUrl;
        this.ws = null;
        this.messagesSent = 0;
        this.messagesReceived = 0;
        this.connected = false;
        this.latencies = [];
        this.messageTimestamps = new Map();
    }

    async connect() {
        return new Promise((resolve, reject) => {
            this.ws = new WebSocket(this.targetUrl);
            
            this.ws.on('open', () => {
                this.connected = true;
                
                // Send identification
                this.ws.send(JSON.stringify({
                    type: 'identify',
                    user_id: this.userId
                }));
                
                resolve();
            });
            
            this.ws.on('message', (data) => {
                try {
                    const message = JSON.parse(data);
                    this.messagesReceived++;
                    
                    // Calculate latency if this was our message
                    if (message.type === 'message' && message.sender === this.userId) {
                        const messageId = `${message.sender}-${message.message}`;
                        const sentTime = this.messageTimestamps.get(messageId);
                        if (sentTime) {
                            const latency = performance.now() - sentTime;
                            this.latencies.push(latency);
                            this.messageTimestamps.delete(messageId);
                        }
                    }
                } catch (e) {
                    console.error('Error parsing message:', e);
                }
            });
            
            this.ws.on('error', (error) => {
                console.error(`Client ${this.userId} error:`, error);
                reject(error);
            });
            
            this.ws.on('close', () => {
                this.connected = false;
            });
        });
    }

    sendMessage(receiver, message) {
        if (!this.connected) return false;
        
        const messageId = `${this.userId}-${message}`;
        this.messageTimestamps.set(messageId, performance.now());
        
        this.ws.send(JSON.stringify({
            type: 'message',
            receiver: receiver,
            message: message
        }));
        
        this.messagesSent++;
        return true;
    }

    getHistory(otherUser) {
        if (!this.connected) return false;
        
        this.ws.send(JSON.stringify({
            type: 'get_history',
            receiver: otherUser
        }));
        return true;
    }

    disconnect() {
        if (this.ws) {
            this.ws.close();
        }
    }

    getStats() {
        const avgLatency = this.latencies.length > 0 
            ? this.latencies.reduce((a, b) => a + b, 0) / this.latencies.length 
            : 0;
        
        const minLatency = this.latencies.length > 0 ? Math.min(...this.latencies) : 0;
        const maxLatency = this.latencies.length > 0 ? Math.max(...this.latencies) : 0;
        
        return {
            userId: this.userId,
            sent: this.messagesSent,
            received: this.messagesReceived,
            avgLatency: avgLatency.toFixed(2),
            minLatency: minLatency.toFixed(2),
            maxLatency: maxLatency.toFixed(2)
        };
    }
}

class WebSocketStressTest {
    constructor(config) {
        this.config = {
            url: 'ws://localhost:8080/ws',
            clients: 10,
            duration: 30000, // ms
            messageRate: 1, // messages per second per client
            ...config
        };
        this.clients = [];
        this.isRunning = false;
        this.startTime = null;
    }

    async run() {
        console.log(`Starting WebSocket stress test:`);
        console.log(`- URL: ${this.config.url}`);
        console.log(`- Clients: ${this.config.clients}`);
        console.log(`- Duration: ${this.config.duration / 1000}s`);
        console.log(`- Message rate: ${this.config.messageRate} msg/s per client`);
        console.log('');

        this.startTime = performance.now();
        this.isRunning = true;

        // Create and connect clients
        console.log('Creating clients...');
        for (let i = 0; i < this.config.clients; i++) {
            const client = new StressTestClient(`user${i}`, this.config.url);
            this.clients.push(client);
            
            try {
                await client.connect();
                if (i % 10 === 0) {
                    console.log(`Connected ${i + 1}/${this.config.clients} clients`);
                }
                // Small delay between connections
                await this.sleep(50);
            } catch (error) {
                console.error(`Failed to connect client user${i}:`, error);
            }
        }

        console.log(`\nConnected ${this.clients.filter(c => c.connected).length} clients\n`);

        // Start message sending
        this.startMessageSending();

        // Wait for test duration
        await this.sleep(this.config.duration);

        // Stop test
        this.isRunning = false;
        console.log('\nStopping test...');

        // Wait a bit for final messages
        await this.sleep(2000);

        // Disconnect all clients
        this.clients.forEach(client => client.disconnect());

        // Print results
        this.printResults();
    }

    startMessageSending() {
        this.clients.forEach((client, index) => {
            if (!client.connected) return;

            const targetIndex = (index + 1) % this.clients.length;
            const targetUser = `user${targetIndex}`;

            this.sendMessagesForClient(client, targetUser);
        });
    }

    sendMessagesForClient(client, targetUser) {
        const interval = 1000 / this.config.messageRate; // ms between messages
        let messageCount = 0;

        const sendMessage = () => {
            if (!this.isRunning || !client.connected) {
                return;
            }

            messageCount++;
            const message = `Stress test message #${messageCount} at ${new Date().toISOString()}`;
            client.sendMessage(targetUser, message);

            setTimeout(sendMessage, interval);
        };

        // Start sending messages with some jitter
        setTimeout(sendMessage, Math.random() * 1000);
    }

    printResults() {
        const endTime = performance.now();
        const testDuration = (endTime - this.startTime) / 1000; // seconds

        console.log('\n' + '='.repeat(60));
        console.log('STRESS TEST RESULTS');
        console.log('='.repeat(60));

        let totalSent = 0;
        let totalReceived = 0;
        let totalLatencies = [];

        console.log('\nPer-client statistics:');
        this.clients.forEach(client => {
            const stats = client.getStats();
            totalSent += stats.sent;
            totalReceived += stats.received;
            
            if (client.latencies.length > 0) {
                totalLatencies.push(...client.latencies);
            }

            console.log(`${stats.userId}: ${stats.sent} sent, ${stats.received} recv, latency: ${stats.avgLatency}ms (${stats.minLatency}-${stats.maxLatency}ms)`);
        });

        console.log('\nOverall statistics:');
        console.log(`Test duration: ${testDuration.toFixed(2)}s`);
        console.log(`Connected clients: ${this.clients.filter(c => c.connected).length}/${this.config.clients}`);
        console.log(`Total messages sent: ${totalSent}`);
        console.log(`Total messages received: ${totalReceived}`);
        console.log(`Message throughput: ${(totalSent / testDuration).toFixed(2)} msg/s`);
        console.log(`Success rate: ${((totalReceived / totalSent) * 100).toFixed(2)}%`);

        if (totalLatencies.length > 0) {
            const avgLatency = totalLatencies.reduce((a, b) => a + b, 0) / totalLatencies.length;
            const minLatency = Math.min(...totalLatencies);
            const maxLatency = Math.max(...totalLatencies);
            
            console.log(`Average latency: ${avgLatency.toFixed(2)}ms`);
            console.log(`Min latency: ${minLatency.toFixed(2)}ms`);
            console.log(`Max latency: ${maxLatency.toFixed(2)}ms`);
        }

        console.log('='.repeat(60));
    }

    sleep(ms) {
        return new Promise(resolve => setTimeout(resolve, ms));
    }
}

// CLI usage
if (require.main === module) {
    const args = process.argv.slice(2);
    const config = {};

    // Parse command line arguments
    for (let i = 0; i < args.length; i += 2) {
        const key = args[i].replace(/^--/, '');
        const value = args[i + 1];
        
        switch (key) {
            case 'url':
                config.url = value;
                break;
            case 'clients':
                config.clients = parseInt(value);
                break;
            case 'duration':
                config.duration = parseInt(value) * 1000; // convert to ms
                break;
            case 'rate':
                config.messageRate = parseInt(value);
                break;
        }
    }

    const test = new WebSocketStressTest(config);
    test.run().catch(console.error);
}

module.exports = { WebSocketStressTest, StressTestClient };
