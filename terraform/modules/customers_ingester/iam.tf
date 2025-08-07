resource "aws_iam_policy" "customers_uploads_ingester_sqs_read" {
  name        = "customer-uploads-ingester-sqs-read-${var.app_environment}"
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
          "${aws_sqs_queue.customers_upload_ingester_sqs.arn}"
      ]
    }]
}
EOF

}

resource "aws_sqs_queue_policy" "customers_upload_ingester_sns_push_to_sqs" {
  queue_url = aws_sqs_queue.customers_upload_ingester_sqs.id
  policy = <<POLICY
{
  "Version": "2012-10-17",
  "Id": "sqspolicy",
  "Statement": [
    {
      "Sid": "First",
      "Effect": "Allow",
      "Principal": {
        "Service": "sns.amazonaws.com"
      },
      "Action": "sqs:SendMessage",
      "Resource": "${aws_sqs_queue.customers_upload_ingester_sqs.arn}",
      "Condition": {
        "ArnEquals": {
          "aws:SourceArn": "${var.ingestion_s3_sns_topic_arn}"
        }
      }
    }
  ]
}
POLICY
}
