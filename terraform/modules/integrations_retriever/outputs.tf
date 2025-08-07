output "integration_auto_merge_accounts_sqs_name" {
  value = aws_sqs_queue.integration_auto_merge_accounts_queue.name
}

output "integration_auto_merge_accounts_sqs_arn" {
  value = aws_sqs_queue.integration_auto_merge_accounts_queue.arn
}

output "integration_auto_merge_accounts_sqs_get_policy_arn" {
  value = aws_iam_policy.integration_auto_merge_accounts_read_sqs_policy.arn
}