locals {
  sqs_batch_size       = "1"
  lambda_function_name = "CommandsExcAsyncProxy"
  file_name            = "../../../build/commands_executor_async_proxy.zip"
}

module "commands_executor_async_proxy_lambda" {
  source = "git@github.com:paliq-io/terraform-modules.git//lambda"

  # Name (should match the file name.zip)
  lambda_function_name = local.lambda_function_name
  file_name            = local.file_name
  runtime              = "provided.al2"
  handler              = "commands_executor_async_proxy"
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
    USAGE_ENVIRONMENT                          = var.app_environment
    USAGE_REGION                               = var.region
    USAGE_LOGLEVEL                             = "INFO"
    USAGE_EXECUTORLAMBDAARN = var.commands_executor_arn
  }
}

resource "aws_iam_role_policy_attachment" "lambda_sqs_read" {
  role       = module.commands_executor_async_proxy_lambda.lambda_role_name
  policy_arn = aws_iam_policy.commands_executor_async_proxy_read_sqs_policy.arn
}

resource "aws_lambda_event_source_mapping" "lambda_sqs_mapping" {
  event_source_arn = aws_sqs_queue.commands_executor_async_proxy_queue.arn
  function_name    = module.commands_executor_async_proxy_lambda.lambda_arn
  batch_size       = local.sqs_batch_size
}
resource "aws_iam_role_policy_attachment" "lambda_invoke_policy" {
  role       = module.commands_executor_async_proxy_lambda.lambda_role_name
  policy_arn = aws_iam_policy.lambda_invoke_policy.arn
}
