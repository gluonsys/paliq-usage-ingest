resource "aws_iam_policy" "usage_aggregator_read_sqs_policy" {
  name        = "usage-aggregator-sqs-read-${var.app_environment}"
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
          "${var.aggregation_schedule_queue_arn}"
      ]
    }]
}
EOF
}


resource "aws_iam_policy" "lambda_invoke_policy" {
  name        = "usage-aggregator-lambda-invoke-policy-${var.region}"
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