locals {
  sqs_batch_size       = "1"
  lambda_function_name = "UsageFileIngester"
  file_name            = "../../../build/usage_file_ingester.zip"
}




module "uploads_ingester_lambda" {
  source = "git@github.com:paliq-io/terraform-modules.git//lambda"

  # Name (should match the file name.zip)
  lambda_function_name = local.lambda_function_name
  file_name            = local.file_name
  runtime              = "provided.al2"
  handler              = "usage_file_ingester"
  memory_size          = var.lambda_memory_size
  timeout              = 840
  source_code_hash     = filebase64sha256(local.file_name)

  reserved_concurrent_executions = var.lambda_concurrent_executions
  account_id                     = var.account_id
  # Environment
  app_environment    = var.app_environment
  region             = var.primary_region
  security_group_ids = var.security_group_ids
  subnet_ids         = var.subnet_ids

  environment = {
    USAGE_ENVIRONMENT            = var.app_environment
    USAGE_REGION                 = var.primary_region
    USAGE_METRICSKINESISSTREAM   = var.metrics_stream_name
    USAGE_METRICSINGESTIONBUCKET = var.ingestion_bucket
    USAGE_JOBCONTROLTABLE        = var.job_control_table_name
    USAGE_MAXCHUNKBYTES          = var.max_chunk_bytes
    USAGE_MAXCHUNKWORKERSSIZE    = var.max_chunk_workers_size
    USAGE_MAXJOBTIMEOVERSECONDS  = var.max_job_time_over_seconds
    USAGE_MAXMETRICSINREQUEST    = var.max_metrics_in_request
    USAGE_DBURL                  = var.db_url
    USAGE_DBNAME                 = var.db_name
    USAGE_DBUSER                 = var.db_user_name
    USAGE_DBPASSWORDSTORE        = var.db_password_ssm_store
    USAGE_DBPORT                 = 5432
    USAGE_LOGLEVEL               = "INFO"
  }
}


resource "aws_sqs_queue" "upload_ingester_sqs_deadletter" {
  name = "upload-ingester-deadletter-${var.app_environment}-${var.primary_region}"
}

resource "aws_sqs_queue" "upload_ingester_sqs" {
  name                       = "upload-ingester-${var.app_environment}-${var.primary_region}"
  delay_seconds              = 10
  visibility_timeout_seconds = 960
  max_message_size           = 2048
  message_retention_seconds  = 86400
  receive_wait_time_seconds  = 10

  redrive_policy = jsonencode({
    deadLetterTargetArn = aws_sqs_queue.upload_ingester_sqs_deadletter.arn
    maxReceiveCount     = 3
  })

  tags = {
    Environment = var.app_environment
  }
  lifecycle {
    prevent_destroy = false
  }
}


resource "aws_sns_topic_subscription" "metrics_upload_ingestion_sqs_target" {
  topic_arn = var.ingestion_s3_sns_topic_arn
  protocol  = "sqs"
  endpoint  = aws_sqs_queue.upload_ingester_sqs.arn
}

resource "aws_iam_role_policy_attachment" "lambda_sqs_read" {
  role       = module.uploads_ingester_lambda.lambda_role_name
  policy_arn = aws_iam_policy.uploads_ingester_sqs_read.arn
}

resource "aws_lambda_event_source_mapping" "lambda_sqs_mapping" {
  event_source_arn = aws_sqs_queue.upload_ingester_sqs.arn
  function_name    = module.uploads_ingester_lambda.lambda_arn
  batch_size       = local.sqs_batch_size
}

resource "aws_iam_role_policy_attachment" "lambda_s3_policy_attachment" {
  role       = module.uploads_ingester_lambda.lambda_role_name
  policy_arn = var.ingestion_bucket_put_policy_arn
}

resource "aws_iam_role_policy_attachment" "lambda_kinesis_policy_attachment" {
  role       = module.uploads_ingester_lambda.lambda_role_name
  policy_arn = var.metrics_stream_kinesis_access_policy_arn
}

resource "aws_iam_role_policy_attachment" "job_control_dynamodb_policy_attachment" {
  role       = module.uploads_ingester_lambda.lambda_role_name
  policy_arn = var.job_control_table_access_policy_arn
}

resource "aws_iam_role_policy_attachment" "metrics_loader_post_processing_sqs_policy_attachment" {
  role       = module.uploads_ingester_lambda.lambda_role_name
  policy_arn = var.metrics_ingestion_post_processing_sqs_policy_arn
}