/**
 * Order processor agent - TypeScript example.
 *
 * Receives orders via SSE stream. No webhook endpoint needed.
 *
 * Usage:
 *   export AXME_API_KEY="<agent-key>"
 *   npx tsx agent.ts
 */

import { AxmeClient } from "@axme/axme";

const AGENT_ADDRESS = "order-processor-demo";

async function handleIntent(client: AxmeClient, intentId: string) {
  const intentData = await client.getIntent(intentId);
  const intent = intentData.intent ?? intentData;
  let payload = intent.payload ?? {};
  if (payload.parent_payload) {
    payload = payload.parent_payload;
  }

  const orderId = payload.order_id ?? "unknown";
  const customer = payload.customer ?? "unknown";
  const items = payload.items ?? [];
  const total = payload.total ?? 0;

  console.log(`  Order: ${orderId}`);
  console.log(`  Customer: ${customer}`);
  console.log(`  Items: ${items.length}, Total: $${total}`);

  console.log(`  Validating inventory...`);
  await new Promise((r) => setTimeout(r, 1000));

  console.log(`  Processing payment...`);
  await new Promise((r) => setTimeout(r, 1000));

  console.log(`  Scheduling fulfillment...`);
  await new Promise((r) => setTimeout(r, 1000));

  const result = {
    action: "complete",
    order_id: orderId,
    status: "confirmed",
    items_reserved: items.length,
    estimated_ship_date: "2026-04-02",
    tracking_id: `TRK-${orderId.slice(-5)}`,
    processed_at: new Date().toISOString(),
  };

  await client.resumeIntent(intentId, result, { ownerAgent: AGENT_ADDRESS });
  console.log(`  Order ${orderId} confirmed. Tracking: ${result.tracking_id}`);
}

async function main() {
  const apiKey = process.env.AXME_API_KEY;
  if (!apiKey) {
    console.error("Error: AXME_API_KEY not set.");
    process.exit(1);
  }

  const client = new AxmeClient({ apiKey });

  console.log(`Agent listening on ${AGENT_ADDRESS}...`);
  console.log("Waiting for intents (Ctrl+C to stop)\n");

  for await (const delivery of client.listen(AGENT_ADDRESS)) {
    const intentId = delivery.intent_id;
    const status = delivery.status;

    if (!intentId) continue;

    if (["DELIVERED", "CREATED", "IN_PROGRESS"].includes(status)) {
      console.log(`[${status}] Intent received: ${intentId}`);
      try {
        await handleIntent(client, intentId);
      } catch (e) {
        console.error(`  Error processing intent: ${e}`);
      }
    }
  }
}

main().catch(console.error);
