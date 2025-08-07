locals {
  sqs_batch_size       = "1"
  lambda_function_name = "UsageScheduledMeterCreator"
  file_name            = "../../../build/usage_meter_creator.zip"
}

module "usage_scheduled_meter_creator_lambda" {
  source = "git@github.com:paliq-io/terraform-modules.git//lambda"

  # Name (should match the file name.zip)
  lambda_function_name = local.lambda_function_name
  file_name            = local.file_name
  runtime              = "provided.al2"
  handler              = "usage_meter_creator"
  memory_size          = var.lambda_memory_size
  timeout              = 550
  source_code_hash     = filebase64sha256(local.file_name)

  reserved_concurrent_executions = var.lambda_concurrent_executions
  account_id                     = var.account_id
  # Environment
  app_environment    = var.app_environment
  region             = var.region
  security_group_ids = var.security_group_ids
  subnet_ids         = var.subnet_ids

  environment = {
    USAGE_ENVIRONMENT           = var.app_environment
    USAGE_REGION                = var.region
    USAGE_JOBCONTROLTABLE       = var.job_control_table_name
    USAGE_DBURL                 = var.db_url
    USAGE_DBNAME                = var.db_name
    USAGE_DBUSER                = var.db_user_name
    USAGE_DBPASSWORDSTORE       = var.db_password_ssm_store
    USAGE_DBPORT                = 5432
    USAGE_TSDBHOST              = var.tsdb_host
    USAGE_TSDBUSER              = var.tsdb_user_name
    USAGE_TSDBPASSWORDSTORE     = var.tsdb_password_ssm_store
    USAGE_TSDBDATABASE          = var.tsdb_db
    USAGE_TSDBPORT              = var.tsdb_port
    USAGE_TSDBONRDS             = var.tsdb_on_rds
    USAGE_LOGLEVEL              = "INFO"
  }
}

resource "aws_cloudwatch_event_target" "cloudwatch_trigger_lambda_target" {
  target_id = module.usage_scheduled_meter_creator_lambda.lambda_function_name
  rule      = aws_cloudwatch_event_rule.trigger_rule.name
  arn       = module.usage_scheduled_meter_creator_lambda.lambda_arn
}

resource "aws_lambda_permission" "cloudwatch_invoke_lambda_permission" {
  statement_id  = "AllowExecutionFromCloudWatch"
  action        = "lambda:InvokeFunction"
  function_name = module.usage_scheduled_meter_creator_lambda.lambda_function_name
  principal     = "events.amazonaws.com"
  source_arn    = aws_cloudwatch_event_rule.trigger_rule.arn
}

resource "aws_cloudwatch_event_rule" "trigger_rule" {
  name                = "usage-meter-creator-scheduler-rule-${var.app_environment}"
  schedule_expression = var.schedule_expression
}

resource "aws_iam_role_policy_attachment" "job_control_dynamodb_policy_attachment" {
  role       = module.usage_scheduled_meter_creator_lambda.lambda_role_name
  policy_arn = var.job_control_table_access_policy_arn
}
