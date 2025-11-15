# Inngest Platform Architecture

## Overview

Inngest is an **event-driven durable execution platform** that enables building reliable, long-running workflows without managing infrastructure for queues, state management, or retry logic.

---

## Architecture Diagram

```
┌────────────────────────────────────────────────────────────────────────┐
│                          YOUR APPLICATION                              │
│                                                                        │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐              │
│  │   Backend    │    │   Services   │    │   Workers    │              │
│  │              │    │              │    │              │              │
│  └──────┬───────┘    └──────┬───────┘    └──────┬───────┘              │
│         │                   │                   │                      │
│         └───────────────────┼───────────────────┘                      │
│                             │                                          │
│                    inngest.send(event)                                 │
└─────────────────────────────┼──────────────────────────────────────────┘
                              │
                              ▼
┌────────────────────────────────────────────────────────────────────────┐
│                         INNGEST PLATFORM                               │
│                                                                        │
│  ┌────────────────────────────────────────────────────────────────┐    │
│  │                      EVENT SYSTEM                              │    │
│  │                                                                │    │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │    │
│  │  │   Events     │  │  Webhooks    │  │  Cron Jobs   │          │    │
│  │  │   Queue      │  │  Receiver    │  │  Scheduler   │          │    │
│  │  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘          │    │
│  │         │                 │                 │                  │    │
│  │         └─────────────────┼─────────────────┘                  │    │
│  │                           │                                    │    │
│  └───────────────────────────┼────────────────────────────────────┘    │
│                              │                                           │
│                              ▼                                           │
│  ┌────────────────────────────────────────────────────────────────┐    │
│  │                   EVENT ROUTER & MATCHER                        │    │
│  │                                                                  │    │
│  │  • Event Filtering (expressions)                                │    │
│  │  • Event Batching                                               │    │
│  │  • Multiple Trigger Matching                                    │    │
│  │  • Delayed Execution Scheduling                                 │    │
│  └───────────────────────────┬────────────────────────────────────┘    │
│                              │                                           │
│                              ▼                                           │
│  ┌────────────────────────────────────────────────────────────────┐    │
│  │              DURABLE EXECUTION ENGINE                           │    │
│  │                                                                  │    │
│  │  ┌──────────────────────────────────────────────────────┐      │    │
│  │  │           FUNCTION ORCHESTRATOR                       │      │    │
│  │  │                                                        │      │    │
│  │  │  • Function Run Management                            │      │    │
│  │  │  • Flow Control (concurrency, throttle, rate limit)   │      │    │
│  │  │  • Priority Queue Management                          │      │    │
│  │  │  • Cancellation Handling                              │      │    │
│  │  └────────────────────┬───────────────────────────────────┘      │    │
│  │                       │                                          │    │
│  │                       ▼                                          │    │
│  │  ┌──────────────────────────────────────────────────────┐      │    │
│  │  │           STEP EXECUTION MANAGER                      │      │    │
│  │  │                                                        │      │    │
│  │  │  • Step State Memoization                             │      │    │
│  │  │  • Independent Step Retry Logic                       │      │    │
│  │  │  • Step-level Error Handling                          │      │    │
│  │  │  • Checkpoint Management                              │      │    │
│  │  └────────────────────┬───────────────────────────────────┘      │    │
│  │                       │                                          │    │
│  │                       ▼                                          │    │
│  │  ┌──────────────────────────────────────────────────────┐      │    │
│  │  │              STATE STORE                              │      │    │
│  │  │                                                        │      │    │
│  │  │  • Function Run State                                 │      │    │
│  │  │  • Step Results Cache                                 │      │    │
│  │  │  • Event History                                      │      │    │
│  │  │  • Execution Logs                                     │      │    │
│  │  └──────────────────────────────────────────────────────┘      │    │
│  └────────────────────────────────────────────────────────────────┘    │
│                              │                                           │
│                              │ HTTP Request per Step                    │
│                              ▼                                           │
└─────────────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                    YOUR INNGEST FUNCTIONS                                │
│                    (Deployed in your infrastructure)                     │
│                                                                           │
│  ┌────────────────────────────────────────────────────────────────┐    │
│  │  Function: "user-signup-workflow"                               │    │
│  │                                                                  │    │
│  │  Config:                                                         │    │
│  │    • id: "user-signup-workflow"                                 │    │
│  │    • concurrency: 10                                            │    │
│  │    • retries: 3                                                 │    │
│  │                                                                  │    │
│  │  Trigger:                                                        │    │
│  │    • event: "user/signup.completed"                             │    │
│  │                                                                  │    │
│  │  Handler:                                                        │    │
│  │    ┌──────────────────────────────────────────────┐            │    │
│  │    │  step.run("send-welcome-email")              │            │    │
│  │    │         ↓                                     │            │    │
│  │    │  step.sleep("24h")                           │            │    │
│  │    │         ↓                                     │            │    │
│  │    │  step.run("send-onboarding-tips")           │            │    │
│  │    │         ↓                                     │            │    │
│  │    │  step.waitForEvent("user/profile.completed") │            │    │
│  │    │         ↓                                     │            │    │
│  │    │  step.invoke("activate-premium-trial")       │            │    │
│  │    └──────────────────────────────────────────────┘            │    │
│  └────────────────────────────────────────────────────────────────┘    │
│                                                                           │
│  ┌────────────────────────────────────────────────────────────────┐    │
│  │  Function: "data-sync"                                          │    │
│  │                                                                  │    │
│  │  Trigger: cron: "0 */6 * * *"  (every 6 hours)                 │    │
│  │                                                                  │    │
│  │  Handler:                                                        │    │
│  │    step.run("fetch-data") → step.run("transform") →            │    │
│  │    step.run("save-to-db")                                       │    │
│  └────────────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## Core Components

### 1. **Event System**

The entry point for all work in Inngest.

**Components:**
- **Event Queue**: Receives and stores events from your application
- **Webhook Receiver**: Accepts events from third-party services
- **Cron Scheduler**: Generates time-based events

**Event Sources:**
- Application backend via `inngest.send()`
- External webhooks
- Scheduled cron jobs
- Other Inngest functions via `step.sendEvent()`

**Event Structure:**
```json
{
  "name": "user/signup.completed",
  "data": {
    "userId": "123",
    "email": "user@example.com"
  },
  "ts": 1699999999999
}
```

---

### 2. **Event Router & Matcher**

Routes events to appropriate functions based on trigger definitions.

**Capabilities:**
- **Event Filtering**: Match events using expressions (e.g., `event.data.plan == "premium"`)
- **Event Batching**: Group multiple events for efficient processing
- **Multiple Triggers**: Single function can respond to multiple event types
- **Delayed Execution**: Schedule function runs for future timestamps

**Example Matching:**
```
Event: "user/signup.completed" 
  → Matches Function A (trigger: "user/signup.completed")
  → Matches Function B (trigger: "user/*")
  → Skips Function C (trigger: "order/created")
```

---

### 3. **Durable Execution Engine**

The heart of Inngest - manages reliable workflow execution.

#### 3a. **Function Orchestrator**

Manages function lifecycle and execution policies.

**Responsibilities:**
- Create and track function runs
- Apply flow control policies:
  - **Concurrency**: Limit simultaneous runs
  - **Throttling**: Rate limit execution (e.g., 10 runs per minute)
  - **Debouncing**: Delay execution until events stop
  - **Rate Limiting**: Control execution frequency
  - **Priority**: Order function execution
- Handle cancellation requests
- Manage function versioning

**Flow Control Example:**
```go
Config{
  Concurrency: 5,           // Max 5 concurrent runs
  Throttle: {
    Limit: 100,
    Period: "1m",           // Max 100 runs per minute
  },
  Priority: "high",         // Execute before lower priority
}
```

#### 3b. **Step Execution Manager**

Orchestrates individual steps within functions.

**Key Features:**
- **Memoization**: Caches successful step results
- **Independent Retry**: Failed steps retry without re-running successful ones
- **Checkpointing**: Each step is a recoverable checkpoint
- **Step Counter**: Tracks step executions in loops

**Step Execution Flow:**
```
Step 1: "fetch-data" 
  → Execute → Success → Memoize result
  
Step 2: "process-data"
  → Execute → Failure → Retry (Step 1 not re-executed)
  → Execute → Success → Memoize result
  
Step 3: "save-data"
  → Execute → Uses memoized results from Steps 1 & 2
```

#### 3c. **State Store**

Persistent storage for execution state.

**Stored Data:**
- Function run status and metadata
- Step results and memoized values
- Event history and payloads
- Execution logs and traces
- Retry attempts and error details

---

### 4. **Step Types**

Different step methods for various workflow patterns.

| Step Method | Purpose | Use Case |
|-------------|---------|----------|
| `step.run()` | Execute retriable code | API calls, DB operations, business logic |
| `step.sleep()` | Pause for duration | Delays, rate limiting, waiting periods |
| `step.sleepUntil()` | Pause until timestamp | Schedule-based workflows |
| `step.waitForEvent()` | Wait for specific event | Human approval, external triggers |
| `step.invoke()` | Call another function | Function composition, fan-out |
| `step.sendEvent()` | Emit new event | Trigger other workflows |

---

### 5. **Your Inngest Functions**

Functions deployed in your infrastructure, invoked by Inngest via HTTP.

**Function Anatomy:**

```go
inngest.CreateFunction(
  // 1. CONFIG
  inngest.FunctionConfig{
    ID:          "process-order",
    Concurrency: 10,
    Retries:     3,
  },
  
  // 2. TRIGGER
  inngest.EventTrigger("order/created", nil),
  
  // 3. HANDLER
  func(ctx context.Context, input inngest.Input[OrderEvent]) (any, error) {
    // Access event data
    order := input.Event.Data
    
    // Execute steps
    payment := step.Run(ctx, "process-payment", func(ctx context.Context) (Payment, error) {
      return processPayment(order)
    })
    
    step.Run(ctx, "send-confirmation", func(ctx context.Context) error {
      return sendEmail(order.Email, payment)
    })
    
    return nil, nil
  },
)
```

---

## Data Flow

### Complete Request Flow

```
1. Application Event
   └─> inngest.send({ name: "user/signup", data: {...} })

2. Event System
   └─> Receives event
   └─> Stores in queue
   └─> Forwards to Router

3. Event Router
   └─> Matches event against function triggers
   └─> Applies filters and batching rules
   └─> Creates function run(s)

4. Function Orchestrator
   └─> Checks flow control policies (concurrency, throttle)
   └─> Queues function run with priority
   └─> Initiates execution

5. Step Execution Manager
   └─> HTTP POST to your function endpoint
   └─> Function executes first step
   └─> Returns step result
   └─> Memoizes result in State Store

6. Repeat for Each Step
   └─> HTTP POST with step context
   └─> Function executes next step (previous steps skipped)
   └─> Returns result
   └─> Continues until completion

7. Function Completion
   └─> Final state stored
   └─> Logs and traces available
   └─> Monitoring updated
```

---

## Key Architectural Principles

### 1. **Event-Driven**
- All work triggered by events
- Decouples producers from consumers
- Enables flexible, scalable architectures

### 2. **Durable Execution**
- State persisted across failures
- Automatic retries with exponential backoff
- Long-running workflows (days, weeks, months)

### 3. **Step-Based Checkpointing**
- Each step is an atomic unit
- Failed steps retry independently
- No redundant work on retries

### 4. **HTTP-Based Invocation**
- Functions run in your infrastructure
- Inngest calls via HTTP per step
- No vendor lock-in, use any hosting

### 5. **Zero Infrastructure**
- No queues to manage
- No state stores to maintain
- No retry logic to implement

---

## Common Patterns

### Background Jobs
```
User Request → Send Event → Function Executes Async
```

### Scheduled Tasks
```
Cron Schedule → Generate Event → Function Executes
```

### Multi-Step Workflows
```
Event → Step 1 → Step 2 → Step 3 → Completion
         ↓        ↓        ↓
      Checkpoint Checkpoint Checkpoint
```

### Fan-Out Pattern
```
Event → Function A → step.invoke(B1)
                  → step.invoke(B2)
                  → step.invoke(B3)
```

### Wait for Event Pattern
```
Step 1 → Step 2 → step.waitForEvent("approval") → Step 3
                         ↑
                    (waits indefinitely)
```

### Human-in-the-Loop
```
Step 1 → Send Notification → step.waitForEvent("user/approved") → Step 2
```

---

## Monitoring & Observability

The platform provides:
- **Real-time monitoring** of function runs
- **Execution traces** showing step-by-step progress
- **Error tracking** with stack traces
- **Performance metrics** (duration, success rate)
- **Event history** and replay capabilities
- **Local dev server** for testing

---

## SDK Support

- **TypeScript/JavaScript**: Full-featured SDK
- **Python**: Full-featured SDK
- **Go**: Full-featured SDK
- **REST API**: Direct HTTP integration

---

## Summary

Inngest's architecture separates concerns into distinct layers:

1. **Event Layer**: Receives and routes events
2. **Orchestration Layer**: Manages function execution with flow control
3. **Execution Layer**: Runs steps with durability and retries
4. **Storage Layer**: Persists state and results
5. **Application Layer**: Your functions in your infrastructure

This design enables building complex, reliable workflows without managing infrastructure, while maintaining full control over your code and deployment.
