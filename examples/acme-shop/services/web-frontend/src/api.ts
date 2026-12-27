export async function fetchOrders() {
  const gatewayUrl = process.env.GATEWAY_API_URL || "http://gateway-api:8080";
  return fetch(`${gatewayUrl}/v1/orders`);
}
