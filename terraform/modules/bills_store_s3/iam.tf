resource "aws_s3_bucket_policy" "bucket_policy" {
  bucket = aws_s3_bucket.bills_store_bucket.id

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
                "arn:aws:s3:::bills-store-${var.app_environment}/*",
                "arn:aws:s3:::bills-store-${var.app_environment}"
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

resource "aws_iam_policy" "s3_put_policy" {
  name = "bills-store-put-policy-${var.app_environment}"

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
