output "invoice_workflow_schedule_queue_arn" {
  value = aws_sqs_queue.invoice_workflow_schedule_queue.arn
}
