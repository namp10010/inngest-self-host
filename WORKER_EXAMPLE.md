# Inngest Worker Example

This document provides a complete example of an Inngest worker with various function patterns.

## Complete Worker Implementation

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/inngest/inngestgo"
	"github.com/inngest/inngestgo/step"
)

func main() {
	// Initialize Inngest client
	client, err := inngestgo.NewClient(inngestgo.ClientOpts{
		AppID: "my-app-worker",
		// Optional: EventKey for sending events
		EventKey: "your-event-key",
	})
	if err != nil {
		log.Fatal(err)
	}

	// Register all functions
	registerFunctions(client)

	// Start HTTP server to handle Inngest requests
	log.Println("Worker listening on :8080")
	if err := http.ListenAndServe(":8080", client.Serve()); err != nil {
		log.Fatal(err)
	}
}

func registerFunctions(client *inngestgo.Client) {
	// 1. Background Job - User Signup Workflow
	_, _ = inngestgo.CreateFunction(
		client,
		inngestgo.FunctionOpts{
			ID:      "user-signup-workflow",
			Name:    "User Signup Workflow",
			Retries: inngestgo.IntPtr(3),
		},
		inngestgo.EventTrigger("user/signup.completed", nil),
		UserSignupWorkflow,
	)

	// 2. Scheduled Job - Daily Data Sync
	_, _ = inngestgo.CreateFunction(
		client,
		inngestgo.FunctionOpts{
			ID:   "daily-data-sync",
			Name: "Daily Data Synchronization",
		},
		inngestgo.CronTrigger("0 2 * * *"), // Every day at 2 AM
		DailyDataSync,
	)

	// 3. Workflow with Flow Control - Order Processing
	_, _ = inngestgo.CreateFunction(
		client,
		inngestgo.FunctionOpts{
			ID:   "process-order",
			Name: "Process Order with Throttling",
			// Flow Control: Limit to 10 concurrent executions
			Concurrency: []inngestgo.Concurrency{
				{
					Limit: 10,
				},
			},
			// Throttle: Max 100 orders per minute
			RateLimit: &inngestgo.RateLimit{
				Limit:  100,
				Period: time.Minute,
			},
			Retries: inngestgo.IntPtr(5),
		},
		inngestgo.EventTrigger("order/created", nil),
		ProcessOrder,
	)

	// 4. Fan-out Pattern - Batch Email Sender
	_, _ = inngestgo.CreateFunction(
		client,
		inngestgo.FunctionOpts{
			ID:   "send-batch-emails",
			Name: "Send Batch Emails",
		},
		inngestgo.EventTrigger("email/batch.requested", nil),
		SendBatchEmails,
	)

	// 5. Wait for Event Pattern - Payment Verification
	_, _ = inngestgo.CreateFunction(
		client,
		inngestgo.FunctionOpts{
			ID:   "verify-payment",
			Name: "Verify Payment with Webhook",
		},
		inngestgo.EventTrigger("payment/initiated", nil),
		VerifyPayment,
	)

	// 6. Delayed Function - Send Reminder
	_, _ = inngestgo.CreateFunction(
		client,
		inngestgo.FunctionOpts{
			ID:   "send-reminder",
			Name: "Send Reminder Email",
		},
		inngestgo.EventTrigger("reminder/schedule", nil),
		SendReminder,
	)

	// 7. Multi-step Workflow - Onboarding Flow
	_, _ = inngestgo.CreateFunction(
		client,
		inngestgo.FunctionOpts{
			ID:      "user-onboarding",
			Name:    "User Onboarding Flow",
			Retries: inngestgo.IntPtr(3),
		},
		inngestgo.EventTrigger("user/registered", nil),
		UserOnboarding,
	)
}

// ============================================================================
// 1. Background Job - User Signup Workflow
// ============================================================================

type UserSignupEvent struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Name   string `json:"name"`
}

func UserSignupWorkflow(ctx context.Context, input inngestgo.Input[UserSignupEvent]) (any, error) {
	user := input.Event.Data

	// Step 1: Send welcome email
	_, err := step.Run(ctx, "send-welcome-email", func(ctx context.Context) (string, error) {
		log.Printf("Sending welcome email to %s", user.Email)
		// Simulate email sending
		return sendEmail(user.Email, "Welcome!", "Thanks for signing up!"), nil
	})
	if err != nil {
		return nil, err
	}

	// Step 2: Create user profile
	profile, err := step.Run(ctx, "create-user-profile", func(ctx context.Context) (*UserProfile, error) {
		log.Printf("Creating profile for user %s", user.UserID)
		return createUserProfile(user.UserID, user.Name), nil
	})
	if err != nil {
		return nil, err
	}

	// Step 3: Initialize user settings
	_, err = step.Run(ctx, "initialize-settings", func(ctx context.Context) (bool, error) {
		log.Printf("Initializing settings for user %s", user.UserID)
		return initializeUserSettings(profile.ID), nil
	})
	if err != nil {
		return nil, err
	}

	// Step 4: Send event to trigger other workflows
	_, err = step.SendEvent(ctx, "trigger-onboarding", []inngestgo.Event{
		{
			Name: "user/profile.created",
			Data: map[string]any{
				"user_id":    user.UserID,
				"profile_id": profile.ID,
			},
		},
	})

	return map[string]any{
		"success":    true,
		"user_id":    user.UserID,
		"profile_id": profile.ID,
	}, nil
}

// ============================================================================
// 2. Scheduled Job - Daily Data Sync
// ============================================================================

func DailyDataSync(ctx context.Context, input inngestgo.Input[any]) (any, error) {
	// Step 1: Fetch data from external API
	data, err := step.Run(ctx, "fetch-external-data", func(ctx context.Context) ([]DataRecord, error) {
		log.Println("Fetching data from external API")
		return fetchExternalData(), nil
	})
	if err != nil {
		return nil, err
	}

	// Step 2: Transform data
	transformed, err := step.Run(ctx, "transform-data", func(ctx context.Context) ([]DataRecord, error) {
		log.Printf("Transforming %d records", len(data))
		return transformData(data), nil
	})
	if err != nil {
		return nil, err
	}

	// Step 3: Save to database
	count, err := step.Run(ctx, "save-to-database", func(ctx context.Context) (int, error) {
		log.Println("Saving data to database")
		return saveToDatabase(transformed), nil
	})
	if err != nil {
		return nil, err
	}

	// Step 4: Send notification
	_, err = step.Run(ctx, "send-notification", func(ctx context.Context) (bool, error) {
		log.Printf("Sync completed: %d records processed", count)
		return sendSlackNotification(fmt.Sprintf("Daily sync completed: %d records", count)), nil
	})

	return map[string]any{
		"records_processed": count,
		"timestamp":         time.Now(),
	}, nil
}

// ============================================================================
// 3. Workflow with Flow Control - Order Processing
// ============================================================================

type OrderEvent struct {
	OrderID    string  `json:"order_id"`
	CustomerID string  `json:"customer_id"`
	Amount     float64 `json:"amount"`
	Items      []Item  `json:"items"`
}

type Item struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

func ProcessOrder(ctx context.Context, input inngestgo.Input[OrderEvent]) (any, error) {
	order := input.Event.Data

	// Step 1: Validate order
	_, err := step.Run(ctx, "validate-order", func(ctx context.Context) (bool, error) {
		log.Printf("Validating order %s", order.OrderID)
		return validateOrder(order), nil
	})
	if err != nil {
		return nil, fmt.Errorf("order validation failed: %w", err)
	}

	// Step 2: Check inventory
	available, err := step.Run(ctx, "check-inventory", func(ctx context.Context) (bool, error) {
		log.Printf("Checking inventory for order %s", order.OrderID)
		return checkInventory(order.Items), nil
	})
	if err != nil {
		return nil, err
	}

	if !available {
		// Send out-of-stock notification
		_, _ = step.Run(ctx, "notify-out-of-stock", func(ctx context.Context) (bool, error) {
			return notifyOutOfStock(order.CustomerID, order.OrderID), nil
		})
		return map[string]any{"status": "out_of_stock"}, nil
	}

	// Step 3: Process payment
	paymentID, err := step.Run(ctx, "process-payment", func(ctx context.Context) (string, error) {
		log.Printf("Processing payment for order %s", order.OrderID)
		return processPayment(order.CustomerID, order.Amount), nil
	})
	if err != nil {
		return nil, fmt.Errorf("payment failed: %w", err)
	}

	// Step 4: Reserve inventory
	_, err = step.Run(ctx, "reserve-inventory", func(ctx context.Context) (bool, error) {
		log.Printf("Reserving inventory for order %s", order.OrderID)
		return reserveInventory(order.Items), nil
	})
	if err != nil {
		// Refund payment if inventory reservation fails
		_, _ = step.Run(ctx, "refund-payment", func(ctx context.Context) (bool, error) {
			return refundPayment(paymentID), nil
		})
		return nil, err
	}

	// Step 5: Create shipment
	shipmentID, err := step.Run(ctx, "create-shipment", func(ctx context.Context) (string, error) {
		log.Printf("Creating shipment for order %s", order.OrderID)
		return createShipment(order.OrderID, order.Items), nil
	})
	if err != nil {
		return nil, err
	}

	// Step 6: Send confirmation email
	_, err = step.Run(ctx, "send-confirmation", func(ctx context.Context) (string, error) {
		return sendOrderConfirmation(order.CustomerID, order.OrderID, shipmentID), nil
	})

	return map[string]any{
		"status":      "completed",
		"order_id":    order.OrderID,
		"payment_id":  paymentID,
		"shipment_id": shipmentID,
	}, nil
}

// ============================================================================
// 4. Fan-out Pattern - Batch Email Sender
// ============================================================================

type BatchEmailEvent struct {
	CampaignID string   `json:"campaign_id"`
	UserIDs    []string `json:"user_ids"`
	Subject    string   `json:"subject"`
	Body       string   `json:"body"`
}

func SendBatchEmails(ctx context.Context, input inngestgo.Input[BatchEmailEvent]) (any, error) {
	campaign := input.Event.Data

	// Step 1: Validate campaign
	_, err := step.Run(ctx, "validate-campaign", func(ctx context.Context) (bool, error) {
		log.Printf("Validating campaign %s", campaign.CampaignID)
		return true, nil
	})
	if err != nil {
		return nil, err
	}

	// Step 2: Fan out - invoke individual email functions for each user
	results := make([]string, 0, len(campaign.UserIDs))
	for i, userID := range campaign.UserIDs {
		stepID := fmt.Sprintf("send-email-%d", i)
		
		result, err := step.Run(ctx, stepID, func(ctx context.Context) (string, error) {
			log.Printf("Sending email to user %s", userID)
			// In a real scenario, you might use step.Invoke to call another function
			return sendEmail(userID, campaign.Subject, campaign.Body), nil
		})
		if err != nil {
			log.Printf("Failed to send email to user %s: %v", userID, err)
			continue
		}
		results = append(results, result)
	}

	// Step 3: Update campaign stats
	_, err = step.Run(ctx, "update-campaign-stats", func(ctx context.Context) (bool, error) {
		log.Printf("Campaign %s: sent %d/%d emails", campaign.CampaignID, len(results), len(campaign.UserIDs))
		return updateCampaignStats(campaign.CampaignID, len(results), len(campaign.UserIDs)), nil
	})

	return map[string]any{
		"campaign_id":  campaign.CampaignID,
		"total":        len(campaign.UserIDs),
		"sent":         len(results),
		"failed":       len(campaign.UserIDs) - len(results),
	}, nil
}

// ============================================================================
// 5. Wait for Event Pattern - Payment Verification
// ============================================================================

type PaymentInitiatedEvent struct {
	PaymentID  string  `json:"payment_id"`
	CustomerID string  `json:"customer_id"`
	Amount     float64 `json:"amount"`
}

type PaymentConfirmedEvent struct {
	PaymentID string `json:"payment_id"`
	Status    string `json:"status"`
}

func VerifyPayment(ctx context.Context, input inngestgo.Input[PaymentInitiatedEvent]) (any, error) {
	payment := input.Event.Data

	// Step 1: Initiate payment with payment provider
	providerRef, err := step.Run(ctx, "initiate-payment", func(ctx context.Context) (string, error) {
		log.Printf("Initiating payment %s with provider", payment.PaymentID)
		return initiatePaymentWithProvider(payment.PaymentID, payment.Amount), nil
	})
	if err != nil {
		return nil, err
	}

	// Step 2: Wait for webhook confirmation (up to 10 minutes)
	confirmation, err := step.WaitForEvent[PaymentConfirmedEvent](
		ctx,
		"wait-for-payment-confirmation",
		step.WaitForEventOpts{
			Name:    "Wait for payment confirmation webhook",
			Event:   "payment/confirmed",
			Timeout: 10 * time.Minute,
			// Match only events for this specific payment
			If: inngestgo.StrPtr("event.data.payment_id == async.data.payment_id"),
		},
	)

	if err == step.ErrEventNotReceived {
		// Timeout - payment not confirmed
		_, _ = step.Run(ctx, "handle-timeout", func(ctx context.Context) (bool, error) {
			log.Printf("Payment %s timed out", payment.PaymentID)
			return cancelPayment(payment.PaymentID), nil
		})
		return map[string]any{"status": "timeout"}, nil
	}

	if err != nil {
		return nil, err
	}

	// Step 3: Process confirmed payment
	_, err = step.Run(ctx, "process-confirmation", func(ctx context.Context) (bool, error) {
		log.Printf("Payment %s confirmed with status: %s", payment.PaymentID, confirmation.Data.Status)
		return processPaymentConfirmation(payment.PaymentID, confirmation.Data.Status), nil
	})

	return map[string]any{
		"status":       "confirmed",
		"payment_id":   payment.PaymentID,
		"provider_ref": providerRef,
	}, nil
}

// ============================================================================
// 6. Delayed Function - Send Reminder
// ============================================================================

type ReminderEvent struct {
	UserID  string    `json:"user_id"`
	Message string    `json:"message"`
	SendAt  time.Time `json:"send_at"`
}

func SendReminder(ctx context.Context, input inngestgo.Input[ReminderEvent]) (any, error) {
	reminder := input.Event.Data

	// Step 1: Wait until the scheduled time
	step.SleepUntil(ctx, "wait-until-send-time", reminder.SendAt)

	// Step 2: Check if user still needs reminder
	needsReminder, err := step.Run(ctx, "check-reminder-needed", func(ctx context.Context) (bool, error) {
		log.Printf("Checking if user %s still needs reminder", reminder.UserID)
		return checkIfReminderNeeded(reminder.UserID), nil
	})
	if err != nil {
		return nil, err
	}

	if !needsReminder {
		log.Printf("Reminder no longer needed for user %s", reminder.UserID)
		return map[string]any{"status": "cancelled"}, nil
	}

	// Step 3: Send reminder
	_, err = step.Run(ctx, "send-reminder-message", func(ctx context.Context) (string, error) {
		log.Printf("Sending reminder to user %s", reminder.UserID)
		return sendEmail(reminder.UserID, "Reminder", reminder.Message), nil
	})
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"status":  "sent",
		"user_id": reminder.UserID,
		"sent_at": time.Now(),
	}, nil
}

// ============================================================================
// 7. Multi-step Workflow - Onboarding Flow
// ============================================================================

type UserRegisteredEvent struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Plan   string `json:"plan"`
}

type ProfileCompletedEvent struct {
	UserID string `json:"user_id"`
}

func UserOnboarding(ctx context.Context, input inngestgo.Input[UserRegisteredEvent]) (any, error) {
	user := input.Event.Data

	// Step 1: Send welcome email
	_, err := step.Run(ctx, "send-welcome", func(ctx context.Context) (string, error) {
		return sendEmail(user.Email, "Welcome!", "Complete your profile to get started"), nil
	})
	if err != nil {
		return nil, err
	}

	// Step 2: Wait 24 hours
	step.Sleep(ctx, "wait-24h", 24*time.Hour)

	// Step 3: Wait for profile completion (up to 7 days)
	profileEvent, err := step.WaitForEvent[ProfileCompletedEvent](
		ctx,
		"wait-for-profile",
		step.WaitForEventOpts{
			Name:    "Wait for profile completion",
			Event:   "user/profile.completed",
			Timeout: 7 * 24 * time.Hour,
			If:      inngestgo.StrPtr("event.data.user_id == async.data.user_id"),
		},
	)

	if err == step.ErrEventNotReceived {
		// User didn't complete profile - send reminder
		_, _ = step.Run(ctx, "send-profile-reminder", func(ctx context.Context) (string, error) {
			return sendEmail(user.Email, "Complete Your Profile", "You're missing out!"), nil
		})
		return map[string]any{"status": "incomplete"}, nil
	}

	if err != nil {
		return nil, err
	}

	// Step 4: Send onboarding tips (day 1)
	_, err = step.Run(ctx, "send-tips-day1", func(ctx context.Context) (string, error) {
		return sendEmail(user.Email, "Getting Started Tips", "Here are some tips..."), nil
	})
	if err != nil {
		return nil, err
	}

	// Step 5: Wait 3 days
	step.Sleep(ctx, "wait-3-days", 3*24*time.Hour)

	// Step 6: Send advanced features email
	_, err = step.Run(ctx, "send-advanced-features", func(ctx context.Context) (string, error) {
		return sendEmail(user.Email, "Advanced Features", "Unlock more features..."), nil
	})
	if err != nil {
		return nil, err
	}

	// Step 7: If premium plan, activate trial
	if user.Plan == "premium" {
		_, err = step.Run(ctx, "activate-premium-trial", func(ctx context.Context) (bool, error) {
			log.Printf("Activating premium trial for user %s", user.UserID)
			return activatePremiumTrial(user.UserID), nil
		})
		if err != nil {
			return nil, err
		}
	}

	return map[string]any{
		"status":      "completed",
		"user_id":     user.UserID,
		"profile_id":  profileEvent.Data.UserID,
		"completed_at": time.Now(),
	}, nil
}

// ============================================================================
// Mock Helper Functions (replace with real implementations)
// ============================================================================

type UserProfile struct {
	ID     string
	UserID string
	Name   string
}

type DataRecord struct {
	ID   string
	Data map[string]any
}

func sendEmail(to, subject, body string) string {
	return fmt.Sprintf("email-%d", time.Now().Unix())
}

func createUserProfile(userID, name string) *UserProfile {
	return &UserProfile{ID: "profile-123", UserID: userID, Name: name}
}

func initializeUserSettings(profileID string) bool {
	return true
}

func fetchExternalData() []DataRecord {
	return []DataRecord{{ID: "1", Data: map[string]any{"value": 100}}}
}

func transformData(data []DataRecord) []DataRecord {
	return data
}

func saveToDatabase(data []DataRecord) int {
	return len(data)
}

func sendSlackNotification(message string) bool {
	log.Println("Slack:", message)
	return true
}

func validateOrder(order OrderEvent) bool {
	return order.Amount > 0
}

func checkInventory(items []Item) bool {
	return true
}

func notifyOutOfStock(customerID, orderID string) bool {
	return true
}

func processPayment(customerID string, amount float64) string {
	return fmt.Sprintf("payment-%d", time.Now().Unix())
}

func reserveInventory(items []Item) bool {
	return true
}

func refundPayment(paymentID string) bool {
	return true
}

func createShipment(orderID string, items []Item) string {
	return fmt.Sprintf("shipment-%d", time.Now().Unix())
}

func sendOrderConfirmation(customerID, orderID, shipmentID string) string {
	return "confirmed"
}

func updateCampaignStats(campaignID string, sent, total int) bool {
	return true
}

func initiatePaymentWithProvider(paymentID string, amount float64) string {
	return fmt.Sprintf("provider-ref-%d", time.Now().Unix())
}

func cancelPayment(paymentID string) bool {
	return true
}

func processPaymentConfirmation(paymentID, status string) bool {
	return true
}

func checkIfReminderNeeded(userID string) bool {
	return true
}

func activatePremiumTrial(userID string) bool {
	return true
}
```

## Key Patterns Demonstrated

### 1. **Background Job** (`UserSignupWorkflow`)
- Triggered by event
- Multiple sequential steps
- Sends events to trigger other workflows

### 2. **Scheduled Job** (`DailyDataSync`)
- Cron-based trigger
- Data fetching, transformation, and storage
- Notification on completion

### 3. **Flow Control** (`ProcessOrder`)
- Concurrency limits
- Rate limiting
- Complex multi-step workflow with error handling
- Conditional logic and rollback

### 4. **Fan-out** (`SendBatchEmails`)
- Process multiple items in parallel
- Loop with dynamic step IDs
- Aggregate results

### 5. **Wait for Event** (`VerifyPayment`)
- Asynchronous event waiting
- Timeout handling
- Event matching with expressions

### 6. **Delayed Execution** (`SendReminder`)
- Sleep until specific time
- Conditional execution
- Time-based workflows

### 7. **Multi-step Onboarding** (`UserOnboarding`)
- Combines multiple patterns
- Long-running workflow (days/weeks)
- Event waiting with timeouts
- Conditional paths

## Running the Worker

```bash
# Build
go build -o worker

# Run
./worker

# The worker will listen on :8080 for Inngest requests
```

## Sending Events

```go
// From your application
client.Send(ctx, inngestgo.Event{
    Name: "user/signup.completed",
    Data: map[string]any{
        "user_id": "user-123",
        "email":   "user@example.com",
        "name":    "John Doe",
    },
})
```

## Testing Locally

Use the Inngest Dev Server:

```bash
npx inngest-cli@latest dev
```

Then access the UI at `http://localhost:8288` to see your functions and trigger test events.
