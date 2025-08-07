resource "aws_iam_policy" "usage_bill_creator_read_sqs_policy" {
  name        = "usage-bill-creator-sqs-read-${var.app_environment}"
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
          "${var.billing_schedule_queue_arn}"
      ]
    }]
}
EOF
}


resource "aws_iam_policy" "command_ex_async_sqs_send_policy" {
  name        = "billing-command-ex-async-sqs-${var.region}-${var.app_environment}"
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
