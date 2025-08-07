locals {
  sqs_batch_size       = "1"
  lambda_function_name = "CommandsExecutor"
  file_name            = "../../../build/commands_executor.zip"
}

module "commands_executor_lambda" {
  source = "git@github.com:paliq-io/terraform-modules.git//lambda"

  # Name (should match the file name.zip)
  lambda_function_name = local.lambda_function_name
  file_name            = local.file_name
  handler              = "commands_executor"
  runtime              = "provided.al2"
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
    USAGE_DBURL                                = var.db_url
    USAGE_DBNAME                               = var.db_name
    USAGE_DBUSER                               = var.db_user_name
    USAGE_DBPASSWORDSTORE                      = var.db_password_ssm_store
    USAGE_DBPORT                               = 5432
    USAGE_LOGLEVEL                             = "INFO"
  }
}


resource "aws_iam_role_policy_attachment" "integrations_read_secrets_policy_attachment" {
  role       = module.commands_executor_lambda.lambda_role_name
  policy_arn = aws_iam_policy.commands_executor_secret_manage_access_policy.arn
}
