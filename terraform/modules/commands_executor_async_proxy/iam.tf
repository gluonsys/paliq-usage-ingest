resource "aws_iam_policy" "commands_executor_async_proxy_read_sqs_policy" {
  name        = "commands-executor-async-proxy-sqs-read-${var.app_environment}"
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
          "${aws_sqs_queue.commands_executor_async_proxy_queue.arn}"
      ]
    }]
}
EOF
}

resource "aws_iam_policy" "lambda_invoke_policy" {
  name        = "async-proxy-commands-lambda-invoke-policy-${var.region}"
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