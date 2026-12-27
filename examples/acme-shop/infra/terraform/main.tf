resource "aws_db_instance" "orders_primary" {
  engine = "postgres"
}

resource "aws_elasticache_cluster" "gateway_cache" {
  engine = "redis"
}

resource "aws_sqs_queue" "payments_events" {
  name = "payments-events"
}

resource "aws_s3_bucket" "orders_invoices" {
  bucket = "acme-orders-invoices"
}
