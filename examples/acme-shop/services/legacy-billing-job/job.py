import os

PAYMENTS_GRPC = "payments-service.internal:50051"
# Intentionally unowned orphan calling payments-service via HTTP too
URL = "http://payments-service:8082/internal/reconcile"
