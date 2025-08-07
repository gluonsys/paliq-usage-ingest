resource "aws_iam_policy" "integrations_retriever_read_sqs_policy" {
  name        = "integrations-retriever-sqs-read-${var.app_environment}"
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
          "${var.integrations_schedule_queue_arn}"
      ]
    }]
}
EOF
}

resource "aws_iam_policy" "integrations_secret_manage_access_policy" {
  name        = "integrations-secret-access-${var.app_environment}"
  policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
          "secretsmanager:GetResourcePolicy",
          "secretsmanager:GetSecretValue",
          "secretsmanager:DescribeSecret",
          "secretsmanager:ListSecretVersionIds"
      ],
      "Resource": "arn:aws:secretsmanager:${var.region}:${var.account_id}:secret:${var.app_environment}/integrations/*"
    }
  ]
}
EOF
}