locals {
  file_name            = "../../../build/usage_metrics_loader.zip"
  lambda_function_name = "UsageMetricsLoader"
}

module "usage_metrics_loader" {
  source                         = "git@github.com:paliq-io/terraform-modules.git//lambda"
  lambda_function_name           = local.lambda_function_name
  file_name                      = local.file_name
  description                    = var.description
  runtime                        = "provided.al2"
  handler                        = "usage_metrics_loader"
  app_environment                = var.app_environment
  region                         = var.primary_region
  security_group_ids             = var.security_group_ids
  subnet_ids                     = var.subnet_ids
  timeout                        = var.timeout
  memory_size                    = var.memory_size
  reserved_concurrent_executions = var.reserved_concurrent_executions
  source_code_hash               = filebase64sha256(local.file_name)
  account_id                     = var.account_id
  environment = {
    USAGE_REGION                     = var.primary_region
    USAGE_TSDBHOST                   = var.tsdb_host
    USAGE_TSDBUSER                   = var.tsdb_user_name
    USAGE_TSDBPASSWORDSTORE          = var.tsdb_password_ssm_store
    USAGE_TSDBDATABASE               = var.tsdb_db
    USAGE_TSDBPORT                   = var.tsdb_port
    USAGE_TSDBONRDS                  = var.tsdb_on_rds
    USAGE_AGGREGATIONADHOCOUTSQSNAME = var.aggregation_adhoc_sqs_name
    USAGE_POSTPROCESSINGSQSNAME      = var.post_processing_sqs_name
    USAGE_LOGLEVEL                   = "INFO"
  }
}

resource "aws_lambda_event_source_mapping" "event_source_mapping" {
  event_source_arn  = var.metrics_stream_arn
  enabled           = true
  function_name     = module.usage_metrics_loader.lambda_function_name
  starting_position = "LATEST"
  batch_size        = 100
  #TODO Add a destination for failed records here.
  // the oldest messages we will get should be set to the retention period of the kinesis stream to prevent data loss
  maximum_record_age_in_seconds = var.metrics_stream_retention_period * 60 * 60
}

resource "aws_iam_role_policy_attachment" "metrics_loader_kinesis_policy_attachment" {
  role       = module.usage_metrics_loader.lambda_role_name
  policy_arn = aws_iam_policy.metrics_stream_kinesis_access_policy.arn
}

resource "aws_iam_role_policy_attachment" "metrics_loader_post_processing_sqs_policy_attachment" {
  role       = module.usage_metrics_loader.lambda_role_name
  policy_arn = var.metrics_ingestion_post_processing_sqs_policy_arn
}

resource "aws_iam_role_policy_attachment" "ingestion_bucket_admin_policy_attachment" {
  role       = module.usage_metrics_loader.lambda_role_name
  policy_arn = aws_iam_policy.ingestion_bucket_admin_policy.arn
}

resource "aws_iam_role_policy_attachment" "aggregation_adhoc_sqs_policy_attachment" {
  role       = module.usage_metrics_loader.lambda_role_name
  policy_arn = var.aggregation_adhoc_sqs_policy_arn
}