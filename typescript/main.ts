/**
 * Reliable delivery without webhooks - TypeScript example.
 *
 * Submit an order, get confirmation. No webhook endpoint needed.
 *
 * Usage:
 *   npm install @axme/axme
 *   export AXME_API_KEY="your-key"
 *   npx tsx main.ts
 */

import { AxmeClient } from "@axme/axme";

async function main() {
  const client = new AxmeClient({ apiKey: process.env.AXME_API_KEY! });

  const intentId = await client.sendIntent({
    intentType: "intent.order.process.v1",
    toAgent: "agent://myorg/production/order-processor",
    payload: {
      orderId: "ORD-2026-00142",
      customer: "acme-corp",
      items: [
        { sku: "WIDGET-A", quantity: 100, unitPrice: 24.99 },
        { sku: "GADGET-B", quantity: 50, unitPrice: 49.99 },
      ],
      total: 4999.5,
      priority: "standard",
    },
  });
  console.log(`Intent submitted: ${intentId}`);

  const result = await client.waitFor(intentId);
  console.log(`Final status: ${result.status}`);
}

main().catch(console.error);
