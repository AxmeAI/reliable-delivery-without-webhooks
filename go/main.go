// Reliable delivery without webhooks - Go example.
//
// Submit an order, get confirmation. No webhook endpoint needed.
//
// Usage:
//
//	export AXME_API_KEY="your-key"
//	go run main.go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/AxmeAI/axme-sdk-go/axme"
)

func main() {
	client, err := axme.NewClient(axme.ClientConfig{
		APIKey: os.Getenv("AXME_API_KEY"),
	})
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	ctx := context.Background()

	intentID, err := client.SendIntent(ctx, map[string]any{
		"intent_type": "intent.order.process.v1",
		"to_agent":    "agent://myorg/production/order-processor",
		"order_id":    "ORD-2026-00142",
		"customer":    "acme-corp",
		"total":       4999.50,
		"priority":    "standard",
	}, axme.RequestOptions{})
	if err != nil {
		log.Fatalf("send intent: %v", err)
	}
	fmt.Printf("Intent submitted: %s\n", intentID)

	result, err := client.WaitFor(ctx, intentID, axme.ObserveOptions{})
	if err != nil {
		log.Fatalf("wait: %v", err)
	}
	fmt.Printf("Final status: %v\n", result["status"])
}
