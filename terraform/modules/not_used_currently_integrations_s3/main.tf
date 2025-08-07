locals {
  environment = var.app_environment
  bucket = "integrations-downloads-${local.environment}"
}

resource "aws_s3_bucket" "integrations_downloads_bucket" {
  bucket = local.bucket
}

resource "aws_s3_bucket_server_side_encryption_configuration" "integrations_downloads_bucket_server_side_encryption" {
  bucket = local.bucket
  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "aws:kms"
    }
  }
}

resource "aws_sns_topic" "integrations_download_event_publish" {
  name = "integrations-download-event-sns-${local.environment}"
}



resource "aws_s3_bucket_notification" "integrations_download_notification" {
  bucket = aws_s3_bucket.integrations_downloads_bucket.id

  topic {
    topic_arn = aws_sns_topic.integrations_download_event_publish.arn

    events = [
      "s3:ObjectCreated:*",
    ]

  }
}