data "aws_dynamodb_table" "job_control_table" {
  name     = "job-control-${var.app_environment}-${var.primary_region}"
}


variable "primary_region" {}

variable "app_environment" {
  description = "e2e, staging or prod"
}
resource "aws_iam_policy" "job_control_table_access_policy" {
  name = "job-control-access-policy-${var.app_environment}-${var.primary_region}"
  description = "Job Control table access policy"
  policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
          "dynamodb:BatchGetItem",
          "dynamodb:BatchWriteItem",
          "dynamodb:DeleteItem",
          "dynamodb:PutItem",
          "dynamodb:UpdateItem",
          "dynamodb:GetItem",
          "dynamodb:Query",
          "dynamodb:DescribeTable",
          "dynamodb:Scan"
      ],
      "Resource": [
          "${data.aws_dynamodb_table.job_control_table.arn}",
          "${data.aws_dynamodb_table.job_control_table.arn}/index/*"
      ]
    }]
}
EOF
}

output "job_control_table_access_policy_arn" {
  value = aws_iam_policy.job_control_table_access_policy.arn
}

output "job_control_table_name" {
  value = data.aws_dynamodb_table.job_control_table.name
}