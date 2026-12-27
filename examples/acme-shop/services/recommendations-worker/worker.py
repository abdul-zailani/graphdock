import os

ORDERS_API_BASE = os.getenv("ORDERS_SERVICE_URL", "http://orders-service:8081")
EVENTS_BROKER = os.getenv("ORDERS_KAFKA_BROKERS")
