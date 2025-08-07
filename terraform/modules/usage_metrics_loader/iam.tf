resource "aws_iam_policy" "metrics_stream_kinesis_access_policy" {
  name        = "metrics-loader-kinesis-access-${var.primary_region}-${var.app_environment}"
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
          "${var.metrics_stream_arn}"
      ]
    }]
}
EOF
}

resource "aws_iam_policy" "ingestion_bucket_admin_policy" {
  name        = "ingestion-bucket-admin-${var.primary_region}-${var.app_environment}"
  description = "policy for lambda to administering the ingestion s3 bucket"

  policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": "*",
      "Resource": [
          "${var.ingestion_bucket_arn}"
      ]
    }]
}
EOF
}