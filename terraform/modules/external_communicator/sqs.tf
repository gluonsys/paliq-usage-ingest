resource "aws_sqs_queue" "external_communication_queue" {
  name                      = "external-communication-queue-${var.region}-${var.app_environment}"
  message_retention_seconds = 2 * 86400 // 2 days
  visibility_timeout_seconds = 600
}


resource "aws_iam_policy" "external_communication_sqs_policy" {
  name        = "external-communication-sqs-${var.region}-${var.app_environment}"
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
            aws_sqs_queue.external_communication_queue.arn,
          ]
        }]
    }
  )
}

resource "aws_iam_policy" "external_communicator_read_sqs_policy" {
  name        = "external-communicator-sqs-read-${var.app_environment}"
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
          "${aws_sqs_queue.external_communication_queue.arn}"
      ]
    }]
}
EOF
}
