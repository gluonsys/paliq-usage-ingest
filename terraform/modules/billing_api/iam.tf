
resource "aws_iam_policy" "s3_get_policy" {
  name = "bills-store-get-policy-${var.app_environment}"

  policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
            "s3:GetObject",
            "s3:GetObjectAcl"
      ],
      "Resource": [
          "arn:aws:s3:::${var.bills_store_bucket}",
          "arn:aws:s3:::${var.bills_store_bucket}/*"
      ]
    }]
}
EOF
}

resource "aws_iam_policy" "command_ex_async_sqs_send_policy" {
  name        = "command-ex-async-sqs-${var.primary_region}-${var.app_environment}"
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
            var.command_ex_async_sqs_arn,
          ]
        }]
    }
  )
}

resource "aws_iam_policy" "lambda_invoke_policy" {
  name        = "billing-api-lambda-invoke-policy-${var.primary_region}"
  description = "Allows the api to invoke a lambda"

  policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Action": [
        "lambda:InvokeFunction"
      ],
      "Effect": "Allow",
      "Resource": "*"
    }
  ]
}
EOF
}