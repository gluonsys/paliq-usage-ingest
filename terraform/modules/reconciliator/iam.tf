resource "aws_iam_policy" "reconciliator_read_sqs_policy" {
  name        = "reconciliator-sqs-read-${var.app_environment}"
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
          "${var.reconciliation_schedule_queue_arn}"
      ]
    }]
}
EOF
}
