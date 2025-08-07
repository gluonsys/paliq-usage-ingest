resource "aws_sqs_queue" "integration_auto_merge_accounts_queue" {
  name                      = "integration-auto-merge-accounts-queue-${var.region}-${var.app_environment}"
  message_retention_seconds = 2 * 86400 // 2 days
  visibility_timeout_seconds = 920
  sqs_managed_sse_enabled = false
}


resource "aws_iam_policy" "integration_auto_merge_accounts_sqs_send_policy" {
  name        = "integration-auto-merge-accounts-sqs-${var.region}-${var.app_environment}"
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
            aws_sqs_queue.integration_auto_merge_accounts_queue.arn,
          ]
        }]
    }
  )
}

resource "aws_iam_policy" "integration_auto_merge_accounts_read_sqs_policy" {
  name        = "integration-auto-merge-accounts-sqs-read-${var.app_environment}"
  description = "policy for reading from sqs"

  policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
          "sqs:GetQueueAttributes",
          "sqs:ReceiveMessage",
          "sqs:DeleteMessage"
      ],
      "Resource": [
          "${aws_sqs_queue.integration_auto_merge_accounts_queue.arn}"
      ]
    }]
}
EOF
}
