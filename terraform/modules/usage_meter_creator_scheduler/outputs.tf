output "meter_creator_schedule_queue_arn" {
  value = aws_sqs_queue.meter_creator_schedule_queue.arn
}

output "meter_creator_adhoc_queue_arn" {
  value = aws_sqs_queue.meter_creator_adhoc_queue.arn
}
output "meter_creator_adhoc_queue_name" {
  value = aws_sqs_queue.meter_creator_adhoc_queue.name
}

output "meter_creator_adhoc_queue_policy_arn" {
  value = aws_iam_policy.usage_meter_creator_send_adhoc_sqs_policy.arn
}