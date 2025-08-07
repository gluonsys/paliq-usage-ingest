locals {
  function_name = "InvoiceWorkflowScheduler"
  file_name     = "../../../build/invoice_workflow_scheduler.zip"
}
module "invoice_workflow_scheduler" {
  source                         = "git@github.com:paliq-io/terraform-modules.git//lambda"
  lambda_function_name           = local.function_name
  runtime                        = "provided.al2"
  handler                        = "invoice_workflow_scheduler"
  file_name                      = local.file_name
  reserved_concurrent_executions = -1
  timeout                        = 60
  region                         = var.region
  account_id                     = var.account_id
  source_code_hash               = filebase64sha256(local.file_name)
  security_group_ids             = var.security_group_ids
  subnet_ids                     = var.subnet_ids
  environment = {
    USAGE_REGION                     = var.region
    USAGE_DBURL                      = var.db_url
    USAGE_DBNAME                     = var.db_name
    USAGE_DBUSER                     = var.db_user_name
    USAGE_DBPASSWORDSTORE            = var.db_password_ssm_store
    USAGE_DBPORT                     = 5432
    USAGE_INVOICESCHEDULEROUTSQSNAME = aws_sqs_queue.invoice_workflow_schedule_queue.name
    USAGE_LOGLEVEL                   = "INFO"
  }
}

resource "aws_cloudwatch_event_target" "cloudwatch_trigger_lambda_target" {
  target_id = module.invoice_workflow_scheduler.lambda_function_name
  rule      = aws_cloudwatch_event_rule.trigger_rule.name
  arn       = module.invoice_workflow_scheduler.lambda_arn
}

resource "aws_lambda_permission" "cloudwatch_invoke_lambda_permission" {
  statement_id  = "AllowExecutionFromCloudWatch"
  action        = "lambda:InvokeFunction"
  function_name = module.invoice_workflow_scheduler.lambda_function_name
  principal     = "events.amazonaws.com"
  source_arn    = aws_cloudwatch_event_rule.trigger_rule.arn
}

resource "aws_cloudwatch_event_rule" "trigger_rule" {
  name                = "invoice-workflow-scheduler-rule-${var.app_environment}"
  schedule_expression = var.schedule_expression
}

resource "aws_iam_role_policy_attachment" "invoice_workflow_schedule_sqs_policy_attachment" {
  role       = module.invoice_workflow_scheduler.lambda_role_name
  policy_arn = aws_iam_policy.invoice_workflow_schedule_sqs_policy.arn
}