output "aggregation_schedule_queue_arn" {
  value = aws_sqs_queue.aggregation_schedule_queue.arn
}

output "aggregation_adhoc_queue_arn" {
  value = aws_sqs_queue.aggregation_adhoc_queue.arn
}
output "aggregation_adhoc_queue_name" {
  value = aws_sqs_queue.aggregation_adhoc_queue.name
}

output "aggregation_adhoc_queue_policy_arn" {
  value = aws_iam_policy.usage_aggregation_send_adhoc_sqs_policy.arn
}