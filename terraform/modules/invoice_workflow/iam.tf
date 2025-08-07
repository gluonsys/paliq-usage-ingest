resource "aws_iam_policy" "invoice_workflow_read_sqs_policy" {
  name        = "invoice-workflow-sqs-read-${var.app_environment}"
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
          "${var.invoice_workflow_schedule_queue_arn}"
      ]
    }]
}
EOF
}

resource "aws_iam_policy" "invoice_workflow_secret_manage_access_policy" {
  name        = "invoice-workflow-secret-access-${var.app_environment}"
  policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
          "secretsmanager:GetSecretValue"
      ],
      "Resource": "arn:aws:secretsmanager:${var.region}:${var.account_id}:secret:${var.app_environment}/integrations/*"
    }
  ]
}
EOF
}

resource "aws_iam_policy" "invoice_workflow_send_email_policy" {
  name        = "invoice-workflow-send-email-${var.app_environment}"
  policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
          "ses:SendEmail",
          "ses:SendRawEmail"
      ],
      "Resource": "arn:aws:ses:${var.region}:${var.account_id}:identity/*"
    }
  ]
}
EOF
}
