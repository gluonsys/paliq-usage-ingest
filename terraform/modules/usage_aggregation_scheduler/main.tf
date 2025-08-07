locals {
  function_name = "UsageAggregationScheduler"
  file_name     = "../../../build/usage_aggregation_scheduler.zip"
}
module "usage_aggregation_scheduler" {
  source                         = "git@github.com:paliq-io/terraform-modules.git//lambda"
  lambda_function_name           = local.function_name
  runtime                        = "provided.al2"
  handler                        = "usage_aggregation_scheduler"
  file_name                      = local.file_name
  reserved_concurrent_executions = -1
  timeout                        = 60
  region                         = var.region
  account_id                     = var.account_id
  source_code_hash               = filebase64sha256(local.file_name)
  security_group_ids             = var.security_group_ids
  subnet_ids                     = var.subnet_ids
  environment = {
    USAGE_REGION                             = var.region
    USAGE_DBURL                              = var.db_url
    USAGE_DBNAME                             = var.db_name
    USAGE_DBUSER                             = var.db_user_name
    USAGE_DBPASSWORDSTORE                    = var.db_password_ssm_store
    USAGE_DBPORT                             = 5432
    USAGE_AGGREGATIONSCHEDULEROUTSQSNAME     = aws_sqs_queue.aggregation_schedule_queue.name
    USAGE_JOBCONTROLTABLE                    = var.job_control_table_name
    USAGE_AGGREGATIONBACKSWEEPWINDOWWIDTHHRS = var.aggregation_back_sweep_window_hrs
    USAGE_LOGLEVEL                           = "INFO"
  }
}

resource "aws_cloudwatch_event_target" "cloudwatch_trigger_lambda_target" {
  target_id = module.usage_aggregation_scheduler.lambda_function_name
  rule      = aws_cloudwatch_event_rule.trigger_rule.name
  arn       = module.usage_aggregation_scheduler.lambda_arn
}

resource "aws_lambda_permission" "cloudwatch_invoke_lambda_permission" {
  statement_id  = "AllowExecutionFromCloudWatch"
  action        = "lambda:InvokeFunction"
  function_name = module.usage_aggregation_scheduler.lambda_function_name
  principal     = "events.amazonaws.com"
  source_arn    = aws_cloudwatch_event_rule.trigger_rule.arn
}

resource "aws_cloudwatch_event_rule" "trigger_rule" {
  name                = "usage-aggregation-scheduler-rule-${var.app_environment}"
  schedule_expression = var.schedule_expression
}

resource "aws_iam_role_policy_attachment" "usage_aggregation_scheduler_sqs_policy_attachment" {
  role       = module.usage_aggregation_scheduler.lambda_role_name
  policy_arn = aws_iam_policy.usage_aggregation_scheduler_send_sqs_policy.arn
}

resource "aws_iam_role_policy_attachment" "job_control_dynamodb_policy_attachment" {
  role       = module.usage_aggregation_scheduler.lambda_role_name
  policy_arn = var.job_control_table_access_policy_arn
}
