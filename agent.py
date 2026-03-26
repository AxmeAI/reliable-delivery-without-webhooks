"""
Order processor agent - receives orders via SSE stream delivery.

No webhook endpoint to build. No retry logic. No dead letter queue.
AXME delivers with at-least-once guarantees via SSE stream.

Usage:
    export AXME_API_KEY="<agent-key>"
    python agent.py
"""

import os
import sys
import time

sys.stdout.reconfigure(line_buffering=True)

from axme import AxmeClient, AxmeClientConfig


AGENT_ADDRESS = "order-processor-demo"


def handle_intent(client, intent_id):
    """Process an order and resume with confirmation."""
    intent_data = client.get_intent(intent_id)
    intent = intent_data.get("intent", intent_data)
    payload = intent.get("payload", {})
    if "parent_payload" in payload:
        payload = payload["parent_payload"]

    order_id = payload.get("order_id", "unknown")
    customer = payload.get("customer", "unknown")
    items = payload.get("items", [])
    total = payload.get("total", 0)
    priority = payload.get("priority", "standard")

    print(f"  Order: {order_id}")
    print(f"  Customer: {customer}")
    print(f"  Items: {len(items)}")
    print(f"  Total: ${total}")
    print(f"  Priority: {priority}")

    print(f"  Validating inventory...")
    time.sleep(1)

    print(f"  Processing payment...")
    time.sleep(1)

    print(f"  Scheduling fulfillment...")
    time.sleep(1)

    result = {
        "action": "complete",
        "order_id": order_id,
        "status": "confirmed",
        "items_reserved": len(items),
        "estimated_ship_date": "2026-04-02",
        "tracking_id": f"TRK-{order_id[-5:]}",
        "processed_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
    }

    client.resume_intent(intent_id, result)
    print(f"  Order {order_id} confirmed. Tracking: {result['tracking_id']}")


def main():
    api_key = os.environ.get("AXME_API_KEY", "")
    if not api_key:
        print("Error: AXME_API_KEY not set.")
        print("Run the scenario first: axme scenarios apply scenario.json")
        print("Then get the agent key from ~/.config/axme/scenario-agents.json")
        sys.exit(1)

    client = AxmeClient(AxmeClientConfig(api_key=api_key))

    print(f"Agent listening on {AGENT_ADDRESS}...")
    print("Waiting for intents (Ctrl+C to stop)\n")

    for delivery in client.listen(AGENT_ADDRESS):
        intent_id = delivery.get("intent_id", "")
        status = delivery.get("status", "")

        if not intent_id:
            continue

        if status in ("DELIVERED", "CREATED", "IN_PROGRESS"):
            print(f"[{status}] Intent received: {intent_id}")
            try:
                handle_intent(client, intent_id)
            except Exception as e:
                print(f"  Error processing intent: {e}")


if __name__ == "__main__":
    main()
