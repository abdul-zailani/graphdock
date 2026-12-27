export const ROUTES = {
  orders: "http://orders-service:8081/orders",
  payments: process.env.PAYMENTS_SERVICE_URL,
  recs: process.env.RECOMMENDATIONS_WORKER_ENDPOINT,
  cache: process.env.GATEWAY_REDIS_URL,
};
// Comment should be ignored: http://payments-service:9999
