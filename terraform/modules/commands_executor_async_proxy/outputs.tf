output "command_sqs_name" {
  value = aws_sqs_queue.commands_executor_async_proxy_queue.name
}

output "command_sqs_arn" {
  value = aws_sqs_queue.commands_executor_async_proxy_queue.arn
}