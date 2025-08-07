variable "primary_region" {}

variable "app_environment" {
  description = "e2e, staging or prod"
}
variable "shards" {
  default = 1
}
variable "metrics_stream_retention_period" {}

resource "aws_kinesis_stream" "paliq_metrics_stream" {
  name             = "Paliq-Metrics_Stream-${var.app_environment}"
  retention_period = var.metrics_stream_retention_period
  encryption_type  = "KMS"
  kms_key_id       = "alias/aws/kinesis"
  stream_mode_details {
    stream_mode = "ON_DEMAND"
  }
}

resource "aws_iam_policy" "metrics_stream_kinesis_access_policy" {
  name        = "metrics-putter-kinesis-access-${var.primary_region}-${var.app_environment}"
  description = "policy for lambda to access the kinesis in primary region"

  policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
          "kinesis:DescribeStream",
          "kinesis:PutRecord",
          "kinesis:GetRecords",
          "kinesis:GetShardIterator",
          "kinesis:ListStreams",
          "kinesis:PutRecords"
      ],
      "Resource": [
          "${aws_kinesis_stream.paliq_metrics_stream.arn}"
      ]
    }]
}
EOF
}


output "metrics_stream_write_policy_arn" {
  value = aws_iam_policy.metrics_stream_kinesis_access_policy.arn
}
output "metrics_stream_arn" {
  value = aws_kinesis_stream.paliq_metrics_stream.arn
}

output "metrics_stream_name" {
  value = aws_kinesis_stream.paliq_metrics_stream.name
}