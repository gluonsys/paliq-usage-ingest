output "ingestion_bucket_arn" {
  value = aws_s3_bucket.ingestion_bucket.arn
}

output "ingestion_bucket" {
  value = aws_s3_bucket.ingestion_bucket.bucket
}

output "ingestion_bucket_put_policy_arn" {
  value = aws_iam_policy.s3_presigner_put_policy.arn
}

output "ingestion_notification_sns_topic_arn" {
  value = aws_sns_topic.ingestion_event_publish.arn
}