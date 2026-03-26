// Order processor agent - Go example.
//
// Receives orders via SSE stream. No webhook endpoint needed.
//
// Usage:
//
//	export AXME_API_KEY="<agent-key>"
//	go run ./cmd/agent/
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/AxmeAI/axme-sdk-go/axme"
)

const agentAddress = "order-processor-demo"

func handleIntent(ctx context.Context, client *axme.Client, intentID string) error {
	intentData, err := client.GetIntent(ctx, intentID, axme.RequestOptions{})
	if err != nil {
		return fmt.Errorf("get intent: %w", err)
	}

	intent, _ := intentData["intent"].(map[string]any)
	if intent == nil {
		intent = intentData
	}
	payload, _ := intent["payload"].(map[string]any)
	if payload == nil {
		payload = map[string]any{}
	}
	if pp, ok := payload["parent_payload"].(map[string]any); ok {
		payload = pp
	}

	orderID, _ := payload["order_id"].(string)
	if orderID == "" {
		orderID = "unknown"
	}
	customer, _ := payload["customer"].(string)
	if customer == "" {
		customer = "unknown"
	}
	total, _ := payload["total"].(float64)
	priority, _ := payload["priority"].(string)
	if priority == "" {
		priority = "standard"
	}

	fmt.Printf("  Order: %s\n", orderID)
	fmt.Printf("  Customer: %s\n", customer)
	fmt.Printf("  Total: $%.2f, Priority: %s\n", total, priority)

	fmt.Println("  Validating inventory...")
	time.Sleep(1 * time.Second)

	fmt.Println("  Processing payment...")
	time.Sleep(1 * time.Second)

	fmt.Println("  Scheduling fulfillment...")
	time.Sleep(1 * time.Second)

	trackingID := fmt.Sprintf("TRK-%s", orderID[len(orderID)-5:])
	result := map[string]any{
		"action":              "complete",
		"order_id":            orderID,
		"status":              "confirmed",
		"estimated_ship_date": "2026-04-02",
		"tracking_id":         trackingID,
		"processed_at":        time.Now().UTC().Format(time.RFC3339),
	}

	_, err = client.ResumeIntent(ctx, intentID, result, axme.RequestOptions{})
	if err != nil {
		return fmt.Errorf("resume intent: %w", err)
	}
	fmt.Printf("  Order %s confirmed. Tracking: %s\n", orderID, trackingID)
	return nil
}

func main() {
	apiKey := os.Getenv("AXME_API_KEY")
	if apiKey == "" {
		log.Fatal("Error: AXME_API_KEY not set.")
	}

	client, err := axme.NewClient(axme.ClientConfig{APIKey: apiKey})
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	ctx := context.Background()

	fmt.Printf("Agent listening on %s...\n", agentAddress)
	fmt.Println("Waiting for intents (Ctrl+C to stop)")

	intents, errCh := client.Listen(ctx, agentAddress, axme.ListenOptions{})

	go func() {
		for err := range errCh {
			log.Printf("Listen error: %v", err)
		}
	}()

	for delivery := range intents {
		intentID, _ := delivery["intent_id"].(string)
		status, _ := delivery["status"].(string)

		if intentID == "" {
			continue
		}

		if status == "DELIVERED" || status == "CREATED" || status == "IN_PROGRESS" {
			fmt.Printf("[%s] Intent received: %s\n", status, intentID)
			if err := handleIntent(ctx, client, intentID); err != nil {
				fmt.Printf("  Error processing intent: %v\n", err)
			}
		}
	}
}
