output "external_communication_sqs_name" {
  value = aws_sqs_queue.external_communication_queue.name
}

output "external_communication_sqs_arn" {
  value = aws_sqs_queue.external_communication_queue.arn
}

output "external_communication_sqs_policy_arn" {
  value = aws_iam_policy.external_communication_sqs_policy.arn
}