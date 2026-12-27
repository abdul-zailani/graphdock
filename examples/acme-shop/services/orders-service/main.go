package main

import "os"

func main() {
	_ = os.Getenv("ORDERS_DATABASE_URL")
	_ = os.Getenv("ORDERS_KAFKA_BROKERS")
	_ = grpc.NewClient("payments-service.internal:50051")
}
