package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/inngest/inngestgo"
)

func main() {
	// Worker configuration - only needs AppID
	// Inngest will call this worker via HTTP
	igClient, err := inngestgo.NewClient(inngestgo.ClientOpts{
		AppID: "billing",
		// Optional: Add signing key for production
		// SigningKey: "your-signing-key",
	})
	if err != nil {
		panic(err)
	}

	// CreateFunction is a factory method which creates new Inngest functions (step functions,
	// or workflows) with a specific configuration.
	_, err = inngestgo.CreateFunction(
		igClient,
		inngestgo.FunctionOpts{
			ID:      "account-created",
			Name:    "Account creation flow",
			Retries: inngestgo.IntPtr(5),
		},
		// Run on every api/account.created event.
		inngestgo.EventTrigger("api/account.created", nil),
		// The function to run.
		AccountCreated,
	)
	if err != nil {
		panic(err)
	}

	log.Println("🚀 Starting Inngest worker on :8080")
	log.Println("📝 Registered function: account-created")
	log.Println("🔗 Inngest endpoint: http://localhost:8080/api/inngest")
	log.Println("⏳ Waiting for events from Inngest...")

	// And serve the functions from an HTTP handler.
	if err := http.ListenAndServe(":8080", igClient.Serve()); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

var testRetry = map[string]int{}

// AccountCreated is a durable function which runs any time the "api/account.created"
// event is received by Inngest.
//
// It is invoked by Inngest, with each step being backed by Inngest's orchestrator.
// Function state is automatically managed, and persists across server restarts,
// cloud migrations, and language changes.
func AccountCreated(ctx context.Context, input inngestgo.Input[AccountCreatedEventData]) (any, error) {

	log.Println("🎉 Function triggered!")

	// Access event data directly
	accountID := input.Event.Data.AccountID

	// You can also access event metadata
	eventName := input.Event.Name

	log.Printf("📧 Processing event: %s", eventName)
	log.Printf("🆔 Account ID: %s", accountID)

	if _, ok := testRetry[accountID]; !ok {
		testRetry[accountID] = 0
	}
	testRetry[accountID]++

	if testRetry[eventName] < 5 {
		log.Printf("Attempt: %d", testRetry[accountID])
		return nil, fmt.Errorf("retrying")
	}

	return map[string]any{
		"success":    true,
		"account_id": accountID,
	}, nil
}

// AccountCreatedEvent represents the fully defined event received when an account is created.
//
// This is shorthand for defining a new Inngest-conforming struct:
//
//	type AccountCreatedEvent struct {
//		Name      string                  `json:"name"`
//		Data      AccountCreatedEventData `json:"data"`
//		User      any                     `json:"user"`
//		Timestamp int64                   `json:"ts,omitempty"`
//		Version   string                  `json:"v,omitempty"`
//	}
type AccountCreatedEvent inngestgo.GenericEvent[AccountCreatedEventData]
type AccountCreatedEventData struct {
	AccountID string `json:"account_id"`
}
