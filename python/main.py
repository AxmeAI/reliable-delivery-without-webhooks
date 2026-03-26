"""
Reliable delivery without webhooks - Python example.

Submit an order, get confirmation. No webhook endpoint,
no retry logic, no dead letter queue. Just send and wait.

Usage:
    pip install axme
    export AXME_API_KEY="your-key"
    python main.py
"""

import os
from axme import AxmeClient, AxmeClientConfig


def main():
    client = AxmeClient(
        AxmeClientConfig(api_key=os.environ["AXME_API_KEY"])
    )

    intent_id = client.send_intent(
        {
            "intent_type": "intent.order.process.v1",
            "to_agent": "agent://myorg/production/order-processor",
            "payload": {
                "order_id": "ORD-2026-00142",
                "customer": "acme-corp",
                "items": [
                    {"sku": "WIDGET-A", "quantity": 100, "unit_price": 24.99},
                    {"sku": "GADGET-B", "quantity": 50, "unit_price": 49.99},
                ],
                "total": 4999.50,
                "priority": "standard",
            },
        }
    )
    print(f"Intent submitted: {intent_id}")

    print("Watching lifecycle...")
    for event in client.observe(intent_id):
        status = event.get("status", "")
        print(f"  [{status}] {event.get('event_type', '')}")
        if status in ("COMPLETED", "FAILED", "TIMED_OUT", "CANCELLED"):
            break

    intent = client.get_intent(intent_id)
    print(f"\nFinal status: {intent['intent']['lifecycle_status']}")


if __name__ == "__main__":
    main()
