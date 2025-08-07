resource "aws_iam_policy" "commands_executor_secret_manage_access_policy" {
  name        = "commands-executor-secret-access-${var.app_environment}"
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
      "Resource": "arn:aws:secretsmanager:${var.region}:${var.account_id}:secret:${var.app_environment}/paliq/*"
    }
  ]
}
EOF
}