# How Inngest Sends Events to Your Worker

Inngest **does NOT push events directly** to your worker. Instead, it uses a **pull-based HTTP model** where Inngest makes HTTP requests to your application. Here's how it works:

## The Communication Flow

```
┌─────────────────────────────────────────────────────────────────┐
│                    YOUR APPLICATION                              │
│                                                                  │
│  ┌────────────────────────────────────────────────────────┐    │
│  │  HTTP Server (e.g., :8080)                             │    │
│  │                                                         │    │
│  │  Route: /api/inngest  (or custom path)                │    │
│  │         │                                               │    │
│  │         └─> client.Serve() handler                     │    │
│  │                                                         │    │
│  │  Registered Functions:                                 │    │
│  │    - user-signup-workflow                              │    │
│  │    - process-order                                     │    │
│  │    - daily-sync                                        │    │
│  └────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────┘
                              ▲
                              │
                              │ HTTP POST Requests
                              │ (one per step)
                              │
┌─────────────────────────────┴───────────────────────────────────┐
│                    INNGEST PLATFORM                              │
│                                                                  │
│  When event "user/signup" is received:                          │
│                                                                  │
│  1. Match event to function triggers                            │
│  2. Create function run                                         │
│  3. Make HTTP POST to:                                          │
│     https://your-app.com/api/inngest                            │
│                                                                  │
│     Body: {                                                     │
│       "event": {...},           // Event data                   │
│       "steps": {},              // Previous step results        │
│       "ctx": {...}              // Execution context            │
│     }                                                           │
│                                                                  │
│  4. Your app executes next step                                 │
│  5. Returns step result                                         │
│  6. Inngest stores result                                       │
│  7. Makes another HTTP POST for next step                       │
│  8. Repeat until function completes                             │
└─────────────────────────────────────────────────────────────────┘
```

## Step-by-Step Execution

### 1. **Your App Exposes an HTTP Endpoint**

```go
// In your main.go
client, _ := inngestgo.NewClient(inngestgo.ClientOpts{
    AppID: "my-app",
})

// Register functions
inngestgo.CreateFunction(client, opts, trigger, handler)

// Serve functions via HTTP
http.ListenAndServe(":8080", client.Serve())
```

This creates an HTTP endpoint (typically `/api/inngest`) that Inngest can call.

### 2. **Inngest Discovers Your Functions**

When you deploy your app, Inngest makes a `GET` request to your endpoint:

```
GET https://your-app.com/api/inngest
```

Your app responds with function definitions:

```json
{
  "functions": [
    {
      "id": "user-signup-workflow",
      "name": "User Signup Workflow",
      "triggers": [
        {"event": "user/signup.completed"}
      ],
      "steps": {...}
    }
  ]
}
```

### 3. **Event Triggers Function**

When an event is sent to Inngest:

```go
client.Send(ctx, inngestgo.Event{
    Name: "user/signup.completed",
    Data: map[string]any{
        "user_id": "123",
        "email": "user@example.com",
    },
})
```

Inngest:
- Receives the event
- Matches it to registered functions
- Creates a function run
- Prepares to execute

### 4. **Inngest Makes HTTP POST for Each Step**

**First Request (Step 1):**

```
POST https://your-app.com/api/inngest
Content-Type: application/json

{
  "event": {
    "name": "user/signup.completed",
    "data": {"user_id": "123", "email": "user@example.com"}
  },
  "steps": {},  // Empty on first request
  "ctx": {
    "run_id": "run_abc123",
    "function_id": "user-signup-workflow"
  }
}
```

Your function executes until the first `step.Run()`:

```go
result, err := step.Run(ctx, "send-welcome-email", func(ctx context.Context) (string, error) {
    return sendEmail(user.Email, "Welcome!", "Thanks!"), nil
})
// Function execution STOPS here
```

Your app returns:

```json
{
  "step": {
    "id": "send-welcome-email",
    "data": "email-sent-xyz"
  }
}
```

**Second Request (Step 2):**

Inngest makes another HTTP POST with the previous step's result:

```
POST https://your-app.com/api/inngest

{
  "event": {...},
  "steps": {
    "send-welcome-email": "email-sent-xyz"  // Memoized result
  },
  "ctx": {...}
}
```

Your function:
- Skips the first step (result injected from `steps`)
- Executes the second `step.Run()`
- Returns the result

This continues until all steps complete.

---

## Key Points

### ✅ **Pull-Based Model**
- Inngest **calls your app** via HTTP
- Your app doesn't need to connect to Inngest
- No persistent connections required

### ✅ **One HTTP Request Per Step**
- Each `step.Run()` = one HTTP request
- Function execution stops after each step
- Results are memoized and passed in subsequent requests

### ✅ **Stateless Worker**
- Your app doesn't maintain state
- Inngest manages all state
- Your app can restart/redeploy without losing progress

### ✅ **Step Memoization**
- Completed steps never re-execute
- Results are cached by Inngest
- Retries only affect failed steps

---

## Complete Example Flow

Let's trace a complete function execution:

### Function Definition

```go
func AccountCreated(ctx context.Context, input inngestgo.Input[AccountData]) (any, error) {
    // Step 1: Sleep
    step.Sleep(ctx, "initial-delay", time.Second)

    // Step 2: Fetch data
    result, err := step.Run(ctx, "fetch-todo", func(ctx context.Context) (*TodoItem, error) {
        return fetchTodo(), nil
    })
    if err != nil {
        return nil, err
    }

    // Step 3: Load author
    _, err = step.Run(ctx, "load-author", func(ctx context.Context) (any, error) {
        return loadUser(result.UserID), nil
    })
    if err != nil {
        return nil, err
    }

    // Step 4: Wait for event
    fn, err := step.WaitForEvent[FunctionCreatedEvent](
        ctx,
        "wait-for-activity",
        step.WaitForEventOpts{
            Event:   "api/function.created",
            Timeout: time.Hour * 72,
        },
    )
    if err == step.ErrEventNotReceived {
        // Handle timeout
        return nil, nil
    }

    return map[string]any{"success": true}, nil
}
```

### Execution Timeline

```
Time: T+0ms
┌─────────────────────────────────────────────────────────────────┐
│ REQUEST 1: Initial Execution                                     │
├─────────────────────────────────────────────────────────────────┤
│ POST /api/inngest                                                │
│ Body: {                                                          │
│   "event": {"name": "api/account.created", "data": {...}},      │
│   "steps": {}                                                    │
│ }                                                                │
│                                                                  │
│ Execution:                                                       │
│   → Discovers step.Sleep("initial-delay", 1s)                   │
│   → STOPS execution                                              │
│                                                                  │
│ Response: {                                                      │
│   "step": {                                                      │
│     "id": "initial-delay",                                       │
│     "sleep_until": "2024-01-01T00:00:01Z"                       │
│   }                                                              │
│ }                                                                │
└─────────────────────────────────────────────────────────────────┘

Time: T+1000ms (after sleep completes)
┌─────────────────────────────────────────────────────────────────┐
│ REQUEST 2: Resume After Sleep                                    │
├─────────────────────────────────────────────────────────────────┤
│ POST /api/inngest                                                │
│ Body: {                                                          │
│   "event": {...},                                                │
│   "steps": {                                                     │
│     "initial-delay": null  // Sleep completed                   │
│   }                                                              │
│ }                                                                │
│                                                                  │
│ Execution:                                                       │
│   → Skips step.Sleep (memoized)                                 │
│   → Executes step.Run("fetch-todo")                             │
│   → Calls fetchTodo()                                            │
│   → STOPS execution                                              │
│                                                                  │
│ Response: {                                                      │
│   "step": {                                                      │
│     "id": "fetch-todo",                                          │
│     "data": {"id": 1, "userId": 123, "title": "..."}           │
│   }                                                              │
│ }                                                                │
└─────────────────────────────────────────────────────────────────┘

Time: T+1050ms
┌─────────────────────────────────────────────────────────────────┐
│ REQUEST 3: Continue Execution                                    │
├─────────────────────────────────────────────────────────────────┤
│ POST /api/inngest                                                │
│ Body: {                                                          │
│   "event": {...},                                                │
│   "steps": {                                                     │
│     "initial-delay": null,                                       │
│     "fetch-todo": {"id": 1, "userId": 123, "title": "..."}     │
│   }                                                              │
│ }                                                                │
│                                                                  │
│ Execution:                                                       │
│   → Skips step.Sleep (memoized)                                 │
│   → Skips step.Run("fetch-todo") (memoized, injects result)    │
│   → Executes step.Run("load-author")                            │
│   → Calls loadUser(123)                                          │
│   → STOPS execution                                              │
│                                                                  │
│ Response: {                                                      │
│   "step": {                                                      │
│     "id": "load-author",                                         │
│     "data": {"id": 123, "name": "John Doe"}                     │
│   }                                                              │
│ }                                                                │
└─────────────────────────────────────────────────────────────────┘

Time: T+1100ms
┌─────────────────────────────────────────────────────────────────┐
│ REQUEST 4: Wait for Event                                        │
├─────────────────────────────────────────────────────────────────┤
│ POST /api/inngest                                                │
│ Body: {                                                          │
│   "event": {...},                                                │
│   "steps": {                                                     │
│     "initial-delay": null,                                       │
│     "fetch-todo": {...},                                         │
│     "load-author": {...}                                         │
│   }                                                              │
│ }                                                                │
│                                                                  │
│ Execution:                                                       │
│   → Skips all previous steps (memoized)                         │
│   → Executes step.WaitForEvent("wait-for-activity")            │
│   → PAUSES function (waiting for event)                         │
│                                                                  │
│ Response: {                                                      │
│   "step": {                                                      │
│     "id": "wait-for-activity",                                   │
│     "wait": {                                                    │
│       "event": "api/function.created",                          │
│       "timeout": "2024-01-04T00:00:00Z"                         │
│     }                                                            │
│   }                                                              │
│ }                                                                │
│                                                                  │
│ Function is now PAUSED, waiting for event...                    │
└─────────────────────────────────────────────────────────────────┘

Time: T+3600000ms (1 hour later, event received)
┌─────────────────────────────────────────────────────────────────┐
│ REQUEST 5: Resume After Event                                    │
├─────────────────────────────────────────────────────────────────┤
│ POST /api/inngest                                                │
│ Body: {                                                          │
│   "event": {...},                                                │
│   "steps": {                                                     │
│     "initial-delay": null,                                       │
│     "fetch-todo": {...},                                         │
│     "load-author": {...},                                        │
│     "wait-for-activity": {                                       │
│       "event": {                                                 │
│         "name": "api/function.created",                         │
│         "data": {"function_id": "fn-456"}                       │
│       }                                                          │
│     }                                                            │
│   }                                                              │
│ }                                                                │
│                                                                  │
│ Execution:                                                       │
│   → Skips all previous steps (memoized)                         │
│   → step.WaitForEvent returns the received event                │
│   → Continues to return statement                                │
│   → Function COMPLETES                                           │
│                                                                  │
│ Response: {                                                      │
│   "data": {"success": true}                                      │
│ }                                                                │
└─────────────────────────────────────────────────────────────────┘
```

---

## Error Handling and Retries

### When a Step Fails

```go
_, err := step.Run(ctx, "api-call", func(ctx context.Context) (any, error) {
    resp, err := http.Get("https://api.example.com/data")
    if err != nil {
        return nil, err  // Step fails
    }
    return resp, nil
})
```

**What Happens:**

```
Request 1: Execute "api-call"
  → HTTP call fails
  → Returns error to Inngest

[Inngest waits with exponential backoff]

Request 2: Retry "api-call" (attempt 2)
  → Previous successful steps are skipped
  → Only "api-call" executes again
  → If fails again, retry continues...

Request 3: Retry "api-call" (attempt 3)
  → Success!
  → Result memoized
  → Function continues to next step
```

### Retry Configuration

```go
inngestgo.CreateFunction(
    client,
    inngestgo.FunctionOpts{
        ID:      "my-function",
        Retries: inngestgo.IntPtr(5),  // Retry up to 5 times
    },
    trigger,
    handler,
)
```

---

## Real-World Example from Your Code

```go
// main.go
func main() {
    igClient, err := inngestgo.NewClient(inngestgo.ClientOpts{
        AppID: "billing",
    })
    if err != nil {
        panic(err)
    }

    // Register function
    _, err = inngestgo.CreateFunction(
        igClient,
        inngestgo.FunctionOpts{
            ID:      "account-created",
            Name:    "Account creation flow",
            Retries: inngestgo.IntPtr(5),
        },
        inngestgo.EventTrigger("api/account.created", nil),
        AccountCreated,
    )

    // Start HTTP server - this is where Inngest will call
    _ = http.ListenAndServe(":8080", igClient.Serve())
}
```

**When Inngest receives `api/account.created` event:**

1. **Discovery** (one-time):
   ```
   GET http://localhost:8080/api/inngest
   → Returns function definitions
   ```

2. **Execution** (per event):
   ```
   POST http://localhost:8080/api/inngest  (Step 1: sleep)
   POST http://localhost:8080/api/inngest  (Step 2: fetch todo)
   POST http://localhost:8080/api/inngest  (Step 3: load author)
   POST http://localhost:8080/api/inngest  (Step 4: wait for event)
   POST http://localhost:8080/api/inngest  (Step 5: complete)
   ```

---

## Alternative: Connect Mode

For containerized environments (Kubernetes, Docker), Inngest also supports **Connect Mode**:

```go
client, _ := inngestgo.NewClient(inngestgo.ClientOpts{
    AppID: "my-app",
})

// Instead of HTTP server, establish WebSocket connection
client.Connect(ctx)
```

**Differences:**
- Your app initiates an **outbound WebSocket** connection to Inngest
- No need to expose HTTP endpoint
- Better for private networks or containers
- Execution model remains the same (step-by-step)

---

## Summary

| Aspect | How It Works |
|--------|--------------|
| **Communication** | Inngest makes HTTP POST to your app |
| **Direction** | Pull-based (Inngest → Your App) |
| **Frequency** | One request per step |
| **State** | Managed by Inngest, not your app |
| **Retries** | Only failed steps retry |
| **Deployment** | Your app can restart without losing progress |
| **Scalability** | Stateless workers, horizontal scaling |

**Key Insight:** Your application is essentially a **stateless function executor**. Inngest handles all orchestration, state management, retries, and scheduling. Your app just needs to expose an HTTP endpoint and execute the code when called.
