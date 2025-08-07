resource "aws_sqs_queue" "meter_creator_adhoc_queue" {
  name                      = "usage-meter-creator-adhoc-queue-${var.region}-${var.app_environment}"
  message_retention_seconds = 1 * 43400 // 1/2 a day
  delay_seconds              = 90
  visibility_timeout_seconds = 600
  max_message_size           = 2048
  receive_wait_time_seconds  = 10
  redrive_policy = jsonencode({
    deadLetterTargetArn = aws_sqs_queue.meter_creator_adhoc_queue_dead_letter.arn
    maxReceiveCount     = 10
  })

  tags = {
    Environment = var.app_environment
  }
  lifecycle {
    prevent_destroy = false
  }
}
resource "aws_sqs_queue" "meter_creator_adhoc_queue_dead_letter" {
  name = "upload-meter-creator-adhoc-deadletter-${var.app_environment}-${var.region}"
}

resource "aws_iam_policy" "usage_meter_creator_send_adhoc_sqs_policy" {
  name        = "usage-meter-creator-send-to-adhoc-queue-${var.region}-${var.app_environment}"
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
            "sqs:GetQueueUrl",
            "sqs:GetQueueAttributes",
            "sqs:ReceiveMessage",
            "sqs:DeleteMessage"
          ],
          Resource : [
            aws_sqs_queue.meter_creator_adhoc_queue.arn,
          ]
        }]
    }
  )
}