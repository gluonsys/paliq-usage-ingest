output "bills_store_bucket_arn" {
  value = aws_s3_bucket.bills_store_bucket.arn
}

output "bills_store_bucket" {
  value = aws_s3_bucket.bills_store_bucket.bucket
}

output "bills_store_bucket_put_policy_arn" {
  value = aws_iam_policy.s3_put_policy.arn
}
