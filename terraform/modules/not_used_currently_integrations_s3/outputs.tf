output "integrations_downloads_bucket_arn" {
  value = aws_s3_bucket.integrations_downloads_bucket.arn
}

output "integrations_downloads_bucket" {
  value = aws_s3_bucket.integrations_downloads_bucket.bucket
}

output "integrations_downloads_notification_sns_topic_arn" {
  value = aws_sns_topic.integrations_download_event_publish.arn
}


output "integrations_downloads_bucket_put_policy_arn" {
  value = aws_iam_policy.s3_put_policy.arn
}

output "integrations_downloads_bucket_get_policy_arn" {
  value = aws_iam_policy.s3_get_policy.arn
}