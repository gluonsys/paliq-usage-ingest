locals {
  environment = var.app_environment
  bucket = "customers-uploads-${local.environment}"
}

resource "aws_s3_bucket" "ingestion_bucket" {
  bucket = local.bucket
}

resource "aws_s3_bucket_server_side_encryption_configuration" "ingestion_bucket_server_side_encryption" {
  bucket = local.bucket
  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "aws:kms"
    }
  }
}

resource "aws_sns_topic" "ingestion_event_publish" {
  name = "customer-ingestion-event-sns-${local.environment}"
}



resource "aws_s3_bucket_notification" "ingestion_notification" {
  bucket = aws_s3_bucket.ingestion_bucket.id

  topic {
    topic_arn = aws_sns_topic.ingestion_event_publish.arn

    events = [
      "s3:ObjectCreated:*",
    ]

  }
}