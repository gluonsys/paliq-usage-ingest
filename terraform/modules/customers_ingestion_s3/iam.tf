resource "aws_s3_bucket_policy" "bucket_policy" {
  bucket = aws_s3_bucket.ingestion_bucket.id

  policy = <<POLICY
{
    "Version": "2012-10-17",
    "Id": "PutObjPolicy",
    "Statement": [
        {
            "Sid": "DenyUnEncryptedObjectUploads",
            "Effect": "Deny",
            "Principal": {
                "AWS": "*"
            },
            "Action": "s3:PutObject",
            "Resource": [
                "arn:aws:s3:::customers-uploads-${var.app_environment}/*",
                "arn:aws:s3:::customers-uploads-${var.app_environment}"
            ],
            "Condition": {
                "StringNotEquals": {
                    "s3:x-amz-server-side-encryption": "aws:kms"
                }
            }
        }
    ]
}
POLICY
}


resource "aws_sns_topic_policy" "ingestion_event_publish_policy" {
  arn    = aws_sns_topic.ingestion_event_publish.arn
  policy = <<POLICY
  {
      "Version":"2012-10-17",
      "Statement":[{
          "Effect": "Allow",
          "Principal": {"Service":"s3.amazonaws.com"},
          "Action": "SNS:Publish",
          "Resource":  "${aws_sns_topic.ingestion_event_publish.arn}",
          "Condition":{
              "ArnLike":{"aws:SourceArn":"${aws_s3_bucket.ingestion_bucket.arn}"}
          }
      }]
  }
  POLICY
}


resource "aws_iam_policy" "s3_presigner_put_policy" {
  name = "customers-uploads-put-policy-${var.app_environment}"
  policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
         "s3:PutObject",
            "s3:PutObjectAcl",
            "s3:GetObject",
            "s3:GetObjectAcl",
            "s3:DeleteObject"
      ],
      "Resource": [
          "arn:aws:s3:::${local.bucket}",
          "arn:aws:s3:::${local.bucket}/*"
      ]
    }]
}
EOF
}