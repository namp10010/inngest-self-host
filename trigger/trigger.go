package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/inngest/inngestgo"
)

func main() {
	url := "http://localhost:8288"
	client, err := inngestgo.NewClient(inngestgo.ClientOpts{
		AppID:           "billing",
		EventAPIBaseURL: &url,
		EventKey:        inngestgo.StrPtr("accounts"),
	})
	if err != nil {
		panic(err)
	}

	if err != nil {
		log.Fatalf(err.Error())
	}

	ctx := context.Background()

	// Send a single event
	fmt.Println("Sending api/account.created event...")

	_, err = client.Send(ctx, inngestgo.Event{
		Name: "api/account.created",
		Data: map[string]any{
			"account_id": "acc_123456",
		},
	})
	if err != nil {
		log.Fatalf("Failed to send event: %v", err)
	}

	fmt.Println("✅ Event sent successfully!")

	// Optional: Send multiple events with different data
	fmt.Println("\nSending additional test events...")

	testAccounts := []string{"acc_789", "acc_101112", "acc_131415"}

	for _, accountID := range testAccounts {
		_, err := client.Send(ctx, inngestgo.Event{
			Name: "api/account.created",
			Data: map[string]any{
				"account_id": accountID,
			},
		})
		if err != nil {
			log.Printf("Failed to send event for %s: %v", accountID, err)
			continue
		}
		fmt.Printf("✅ Sent event for account: %s\n", accountID)

		// Small delay between events
		time.Sleep(100 * time.Millisecond)
	}

	fmt.Println("\n🎉 All events sent!")
}
