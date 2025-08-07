resource "aws_sqs_queue" "reconciliation_schedule_queue" {
  name                      = "reconciliation-scheduler-queue-${var.region}-${var.app_environment}"
  message_retention_seconds = 1 * 43400 // 1/2 a day
  delay_seconds              = 90
  visibility_timeout_seconds = 600
  max_message_size           = 2048
  receive_wait_time_seconds  = 10
  redrive_policy = jsonencode({
    deadLetterTargetArn = aws_sqs_queue.reconciliation_schedule_queue_dead_letter.arn
    maxReceiveCount     = 10
  })

  tags = {
    Environment = var.app_environment
  }
  lifecycle {
    prevent_destroy = false
  }
}
resource "aws_sqs_queue" "reconciliation_schedule_queue_dead_letter" {
  name = "reconciliation-scheduler-deadletter-${var.app_environment}-${var.region}"
}

resource "aws_iam_policy" "reconciliation_scheduler_send_sqs_policy" {
  name        = "reconciliation-scheduler-send-to-queue-${var.region}-${var.app_environment}"
  description = "policy for lambda to access sqs"

  policy = jsonencode(
    {
      "Version" : "2012-10-17",
      "Statement" : [
        {
          Effect : "Allow",
          Action : [
            "sqs:SendMessageBatch",
            "sqs:SendMessage",
            "sqs:GetQueueAttributes",
            "sqs:GetQueueUrl"
          ],
          Resource : [
            aws_sqs_queue.reconciliation_schedule_queue.arn,
          ]
        }]
    }
  )
}