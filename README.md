# Inngest POC - Go Worker

A proof-of-concept implementation of an Inngest worker in Go, demonstrating durable execution, event-driven workflows, and automatic retry logic.

## 📋 Repository Contents

### Core Files
- **`app/main.go`** - Inngest worker application with account creation workflow
- **`app/Dockerfile`** - Multi-stage Docker build for the Go worker
- **`trigger/trigger.go`** - CLI tool to send test events to Inngest

### Configuration
- **`compose.yml`** - Docker Compose setup for worker + Inngest dev server
- **`go.mod` / `go.sum`** - Go module dependencies

### Documentation
- **`doc/INNGEST_ARCHITECTURE.md`** - High-level architecture overview with diagrams
- **`doc/WORKER_EXAMPLE.md`** - 7 complete worker patterns with examples
- **`doc/TRIGGER_PATTERN.md`** - How Inngest communicates with your worker
- **`doc/INNGEST_VS_TEMPORAL.md`** - Detailed comparison with Temporal
- **`doc/DOCKER_SETUP.md`** - Docker deployment guide

---

## 🚀 Quick Start

### Prerequisites
- Docker & Docker Compose
- Go 1.25+ (for running trigger locally)
- curl (for testing)

### 1. Start the Services

```bash
docker-compose up --build
```

This will:
- Build the Go worker image
- Start the worker on `http://localhost:8080`
- Start Inngest dev server on `http://localhost:8288`
- Automatically connect them

**Expected output:**
```
app_1      | 🚀 Starting Inngest worker on :8080
app_1      | 📝 Registered function: account-created
app_1      | 🔗 Inngest endpoint: http://localhost:8080/api/inngest
app_1      | ⏳ Waiting for events from Inngest...

inngest_1  | Inngest dev server running...
```

### 2. Send a Test Event

In a new terminal, send an event via curl:

```bash
curl -X POST http://127.0.0.1:8288/e/accounts \
  -H "Content-Type: application/json" \
  -d '{"name": "api/account.created", "data": {"account_id": "acc_test_123"}}'
```

Or use the Go trigger tool:

```bash
cd trigger
go run trigger.go
```

### 3. Check the Logs

Watch the worker process the event:

```bash
docker-compose logs -f app
```

**Expected output:**
```
app_1 | 🎉 Function triggered!
app_1 | 📧 Processing event: api/account.created
app_1 | 🆔 Account ID: acc_test_123
```

---

## 📊 Architecture

```
┌─────────────────────────────────────────────┐
│  Your Machine (localhost)                   │
│                                             │
│  ┌──────────────────────────────────────┐  │
│  │  Worker (port 8080)                  │  │
│  │  - Receives HTTP POST from Inngest   │  │
│  │  - Processes events step-by-step     │  │
│  │  - Returns results                   │  │
│  └──────────────────────────────────────┘  │
│                                             │
│  ┌──────────────────────────────────────┐  │
│  │  Inngest Dev Server (port 8288)      │  │
│  │  - Manages event orchestration       │  │
│  │  - Calls worker via HTTP             │  │
│  │  - Provides UI at localhost:8288     │  │
│  └──────────────────────────────────────┘  │
└─────────────────────────────────────────────┘
```

---

## 🔄 How It Works

### Event Flow

1. **Send Event**: Event sent to Inngest (via curl or trigger tool)
2. **Inngest Receives**: Inngest receives and stores the event
3. **Match Function**: Inngest matches event to registered function
4. **Call Worker**: Inngest makes HTTP POST to worker endpoint
5. **Execute Step**: Worker executes function until first step
6. **Return Result**: Worker returns step result to Inngest
7. **Repeat**: Inngest makes another POST for next step
8. **Complete**: Function completes when all steps finish

### Example: Account Created Workflow

```
Event: api/account.created
  ↓
Inngest receives event
  ↓
Inngest calls: POST http://localhost:8080/api/inngest
  ↓
Worker executes AccountCreated function
  ↓
Function logs and returns result
  ↓
Inngest stores result
  ↓
Workflow complete
```

---

## 📝 Available Commands

### Docker Compose

```bash
# Start services
docker-compose up --build

# Stop services
docker-compose down

# View logs
docker-compose logs -f

# View worker logs only
docker-compose logs -f app

# View Inngest logs only
docker-compose logs -f inngest

# Rebuild after code changes
docker-compose up --build
```

### Send Events

**Via curl:**
```bash
curl -X POST http://127.0.0.1:8288/e/accounts \
  -H "Content-Type: application/json" \
  -d '{
    "name": "api/account.created",
    "data": {"account_id": "acc_123"}
  }'
```

**Via Go trigger tool:**
```bash
cd trigger
go run trigger.go
```

### Access Inngest UI

Open browser to: `http://localhost:8288`

Features:
- View registered functions
- See execution history
- Replay events
- Monitor performance

---

## 🏗️ Project Structure

```
inngest-poc/
├── app/
│   ├── main.go              # Worker application
│   ├── Dockerfile           # Multi-stage build
│   └── .dockerignore        # Docker build optimization
├── trigger/
│   └── trigger.go           # Event trigger CLI tool
├── doc/
│   ├── INNGEST_ARCHITECTURE.md  # Architecture overview
│   ├── WORKER_EXAMPLE.md        # 7 worker patterns
│   ├── TRIGGER_PATTERN.md       # Communication patterns
│   ├── INNGEST_VS_TEMPORAL.md   # Comparison guide
│   └── DOCKER_SETUP.md          # Docker deployment guide
├── compose.yml              # Docker Compose config
├── go.mod                   # Go module definition
├── go.sum                   # Go module checksums
└── README.md                # This file
```

---

## 🔧 Configuration

### Worker Configuration

Edit `app/main.go`:

```go
igClient, err := inngestgo.NewClient(inngestgo.ClientOpts{
    AppID: "billing",  // Your app ID
})
```

### Function Configuration

Edit `app/main.go`:

```go
inngestgo.CreateFunction(
    igClient,
    inngestgo.FunctionOpts{
        ID:      "account-created",
        Name:    "Account creation flow",
        Retries: inngestgo.IntPtr(5),  // Retry up to 5 times
    },
    inngestgo.EventTrigger("api/account.created", nil),
    AccountCreated,
)
```

### Event Data Structure

Edit `app/main.go`:

```go
type AccountCreatedEventData struct {
    AccountID string `json:"account_id"`
    // Add more fields as needed
}
```

---

## 📚 Documentation

### Understanding Inngest
- **[INNGEST_ARCHITECTURE.md](./doc/INNGEST_ARCHITECTURE.md)** - Complete platform architecture with diagrams
- **[TRIGGER_PATTERN.md](./doc/TRIGGER_PATTERN.md)** - How events flow through the system
- **[WORKER_EXAMPLE.md](./doc/WORKER_EXAMPLE.md)** - 7 complete worker patterns

### Deployment
- **[DOCKER_SETUP.md](./doc/DOCKER_SETUP.md)** - Detailed Docker deployment guide
- **[INNGEST_VS_TEMPORAL.md](./doc/INNGEST_VS_TEMPORAL.md)** - Comparison with Temporal

---

## 🧪 Testing

### Manual Testing

1. Start services:
```bash
docker-compose up --build
```

2. Send test event:
```bash
curl -X POST http://127.0.0.1:8288/e/accounts \
  -H "Content-Type: application/json" \
  -d '{"name": "api/account.created", "data": {"account_id": "test_123"}}'
```

3. Check logs:
```bash
docker-compose logs -f app
```

### Automated Testing

Run the trigger tool to send multiple events:

```bash
cd trigger
go run trigger.go
```

This sends 4 test events with different account IDs.

---

## 🐛 Troubleshooting

### Services Won't Start

```bash
# Clear Docker cache
docker-compose down
docker system prune -a

# Rebuild
docker-compose up --build
```

### Worker Not Receiving Events

1. Check if services are running:
```bash
docker-compose ps
```

2. Check worker logs:
```bash
docker-compose logs app
```

3. Verify Inngest can reach worker:
```bash
docker-compose exec inngest wget -O- http://app:8080/api/inngest
```

### Port Already in Use

Edit `compose.yml`:

```yaml
services:
  app:
    ports:
      - '8081:8080'  # Change host port
  inngest:
    ports:
      - '8289:8288'  # Change host port
```

### Build Fails

Ensure `go.mod` exists in root directory:

```bash
ls -la go.mod go.sum
```

---

## 🚢 Production Deployment

For production deployment:

1. **Update environment variables** in `compose.yml`:
```yaml
environment:
  - INNGEST_DEV=0
  - INNGEST_EVENT_KEY=your-production-key
```

2. **Use production Inngest**:
```yaml
environment:
  - INNGEST_BASE_URL=https://inn.gs
```

3. **Add health checks**:
```yaml
app:
  healthcheck:
    test: ["CMD", "wget", "-q", "-O-", "http://localhost:8080/api/inngest"]
    interval: 30s
    timeout: 3s
    retries: 3
```

4. **Use specific Go version**:
Update `app/Dockerfile` to use specific Go version

---

## 📖 Learning Resources

### Inngest Documentation
- [Inngest Docs](https://www.inngest.com/docs/)
- [Go SDK Reference](https://pkg.go.dev/github.com/inngest/inngestgo)

### Key Concepts
- **Functions**: Durable workflows triggered by events
- **Steps**: Retriable checkpoints within functions
- **Events**: Trigger functions and carry data
- **Memoization**: Caching of step results
- **Durable Execution**: Automatic state management and retries

---

## 🤝 Contributing

To add new patterns or examples:

1. Edit `app/main.go` to add new functions
2. Update `WORKER_EXAMPLE.md` with examples
3. Test with `docker-compose up --build`
4. Send events and verify logs

---

## 📄 License

This is a proof-of-concept project for learning Inngest.

---

## ❓ FAQ

**Q: Can I run this without Docker?**
A: Yes, run `go run app/main.go` directly, but you'll need Inngest dev server running separately.

**Q: How do I add more functions?**
A: Add new functions in `app/main.go` and register them with `inngestgo.CreateFunction()`.

**Q: Can I use this in production?**
A: Yes, but update configuration for production Inngest and add proper error handling.

**Q: How do I debug functions?**
A: Check logs with `docker-compose logs -f app` or use Inngest UI at `localhost:8288`.

**Q: What's the difference between Inngest and Temporal?**
A: See [INNGEST_VS_TEMPORAL.md](./doc/INNGEST_VS_TEMPORAL.md) for detailed comparison.

---

## 🎯 Next Steps

1. ✅ Run `docker-compose up --build`
2. ✅ Send a test event with curl
3. ✅ Check logs with `docker-compose logs -f app`
4. ✅ Explore Inngest UI at `http://localhost:8288`
5. ✅ Read [WORKER_EXAMPLE.md](./doc/WORKER_EXAMPLE.md) for more patterns
6. ✅ Modify `app/main.go` to add your own functions

---

**Happy workflow building! 🚀**
