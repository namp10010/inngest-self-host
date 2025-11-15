# Docker Setup for Inngest POC

## Overview

This setup runs your Inngest worker and the Inngest dev server in Docker containers.

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Docker Network                            │
│                                                              │
│  ┌──────────────────┐         ┌──────────────────┐         │
│  │   app:8080       │◄────────│  inngest:8288    │         │
│  │  (Your Worker)   │         │  (Inngest Dev)   │         │
│  └──────────────────┘         └──────────────────┘         │
│         │                              │                    │
└─────────┼──────────────────────────────┼────────────────────┘
          │                              │
          │ Exposed to host              │ Exposed to host
          ▼                              ▼
    localhost:8080               localhost:8288
```

## Files

- **`app/Dockerfile`**: Multi-stage build for the Go worker
- **`compose.yml`**: Docker Compose configuration
- **`app/.dockerignore`**: Files to exclude from Docker build

## How to Run

### 1. Build and Start Services

```bash
docker-compose up --build
```

This will:
- Build the Go worker image
- Start the worker on port 8080
- Start Inngest dev server on port 8288
- Automatically connect them via Docker network

### 2. Verify Services are Running

**Check logs:**
```bash
docker-compose logs -f
```

You should see:
```
app_1      | 🚀 Starting Inngest worker on :8080
app_1      | 📝 Registered function: account-created
app_1      | 🔗 Inngest endpoint: http://localhost:8080/api/inngest
app_1      | ⏳ Waiting for events from Inngest...

inngest_1  | Inngest dev server running...
```

**Check Inngest UI:**
Open `http://localhost:8288` in your browser

### 3. Send Test Events

From your host machine, run the trigger:

```bash
cd trigger
go run trigger.go
```

Or send events directly to Inngest:

```bash
curl -X POST http://localhost:8288/e/accounts \
  -H "Content-Type: application/json" \
  -d '{
    "name": "api/account.created",
    "data": {
      "account_id": "acc_test_123"
    }
  }'
```

### 4. Watch Worker Logs

```bash
docker-compose logs -f app
```

You should see:
```
app_1 | 🎉 Function triggered!
app_1 | 📧 Processing event: api/account.created
app_1 | 🆔 Account ID: acc_test_123
```

## Useful Commands

### Stop Services
```bash
docker-compose down
```

### Rebuild After Code Changes
```bash
docker-compose up --build
```

### View Logs for Specific Service
```bash
docker-compose logs -f app      # Worker logs
docker-compose logs -f inngest  # Inngest logs
```

### Shell into Worker Container
```bash
docker-compose exec app sh
```

### Clean Up Everything
```bash
docker-compose down -v
docker system prune -a
```

## Troubleshooting

### Worker Not Receiving Events

1. **Check if services can communicate:**
   ```bash
   docker-compose exec inngest wget -O- http://app:8080/api/inngest
   ```

2. **Check worker is registered:**
   - Open http://localhost:8288
   - Look for "billing" app with "account-created" function

3. **Check logs:**
   ```bash
   docker-compose logs app
   docker-compose logs inngest
   ```

### Build Fails

1. **Clear Docker cache:**
   ```bash
   docker-compose down
   docker system prune -a
   docker-compose up --build
   ```

2. **Check go.mod is in root directory:**
   ```bash
   ls -la go.mod go.sum
   ```

### Port Already in Use

If ports 8080 or 8288 are already in use, modify `compose.yml`:

```yaml
services:
  app:
    ports:
      - '8081:8080'  # Change host port
  inngest:
    ports:
      - '8289:8288'  # Change host port
```

## Development Workflow

### 1. Make Code Changes

Edit `app/main.go`

### 2. Rebuild and Restart

```bash
docker-compose up --build
```

### 3. Test

```bash
cd trigger
go run trigger.go
```

### 4. Check Logs

```bash
docker-compose logs -f app
```

## Production Considerations

For production deployment:

1. **Remove dev mode:**
   ```yaml
   environment:
     - INNGEST_DEV=0  # Disable dev mode
   ```

2. **Add signing key:**
   ```yaml
   environment:
     - INNGEST_SIGNING_KEY=your-signing-key
   ```

3. **Use production Inngest:**
   ```yaml
   environment:
     - INNGEST_EVENT_KEY=your-event-key
     - INNGEST_BASE_URL=https://inn.gs
   ```

4. **Add health checks:**
   ```yaml
   app:
     healthcheck:
       test: ["CMD", "wget", "-q", "-O-", "http://localhost:8080/api/inngest"]
       interval: 30s
       timeout: 3s
       retries: 3
   ```

5. **Use specific Go version:**
   Update `app/Dockerfile`:
   ```dockerfile
   FROM golang:1.21-alpine AS builder
   ```

## Network Communication

Inside Docker:
- Worker accessible at: `http://app:8080`
- Inngest accessible at: `http://inngest:8288`

From host machine:
- Worker accessible at: `http://localhost:8080`
- Inngest accessible at: `http://localhost:8288`

The compose file automatically creates a Docker network where services can communicate using their service names.
