output "reconciliation_schedule_queue_arn" {
  value = aws_sqs_queue.reconciliation_schedule_queue.arn
}

output "reconciliation_scheduler_function_arn" {
  value = module.reconciliation_scheduler.lambda_arn
}