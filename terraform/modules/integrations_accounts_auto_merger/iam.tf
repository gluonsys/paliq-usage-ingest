resource "aws_iam_policy" "integrations_accounts_auto_merger_read_sqs_policy" {
  name        = "integrations-accounts-auto-merger-sqs-read-${var.app_environment}"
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
          "${var.integrations_accounts_auto_merger_queue_arn}"
      ]
    }]
}
EOF
}
