locals {
  environment = var.app_environment
  bucket = "bills-store-${local.environment}"
}

resource "aws_s3_bucket" "bills_store_bucket" {
  bucket = local.bucket
}

resource "aws_s3_bucket_server_side_encryption_configuration" "bills_store_bucket_server_side_encryption" {
  bucket = local.bucket
  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "aws:kms"
    }
  }
}


resource "aws_s3_bucket_cors_configuration" "bills_store_bucket" {
  bucket = aws_s3_bucket.bills_store_bucket.id

  cors_rule {
    allowed_headers = ["*"]
    max_age_seconds = 3000
    expose_headers = ["Access-Control-Allow-Origin"]
    allowed_methods = ["GET"]
    allowed_origins = var.allowed_origins
  }

}