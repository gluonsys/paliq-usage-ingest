
locals {
  file_name = "../../../build/apigw_authorizer.zip"
}
module "apigw_authorizer" {
  source                         = "git@github.com:paliq-io/terraform-modules.git//lambda"
  lambda_function_name           = var.lambda_function_name
  file_name                      = local.file_name
  description                    = var.description
  runtime                        = "provided.al2"
  handler                        = "apigw_authorizer"
  app_environment                = var.app_environment
  region                         = var.region
  security_group_ids             = var.security_group_ids
  subnet_ids                     = var.subnet_ids
  timeout                        = var.timeout
  memory_size                    = var.memory_size
  reserved_concurrent_executions = var.reserved_concurrent_executions
  source_code_hash               = filebase64sha256(local.file_name)
  layers                         = var.layers
  account_id                     = var.account_id
  environment = {

    USAGE_REGION               = var.region
    USAGE_USERPOOLID           = var.userPoolId
    USAGE_APPCLIENTID          = var.appClientId
    USAGE_ADMINPOOLID          = var.adminPoolId
    USAGE_ADMINAPPCLIENTID     = var.adminAppClientId
    USAGE_DBURL                = var.db_url
    USAGE_DBNAME               = var.db_name
    USAGE_DBUSER               = var.db_user_name
    USAGE_DBPASSWORDSTORE      = var.db_password_ssm_store
    USAGE_DBPORT               = 5432
    USAGE_LOGLEVEL             = "INFO"
    USAGE_READONLYPOLICYNAME   = "${var.app_environment}-read-only"
    USAGE_ALLOWWRITEPOLICYNAME = "${var.app_environment}-write-authorized"
    USAGE_APIKEYSECRET         = "${var.app_environment}/apiKeys/salt"
    USAHE_HASHSALT             = "hash_salt"
    USAGE_ENVIRONMENT          = var.app_environment
  }

}

resource "aws_lambda_permission" "apigw_authorizer_lambda_permission" {
  action        = "lambda:InvokeFunction"
  function_name = module.apigw_authorizer.lambda_function_name
  principal     = "apigateway.amazonaws.com"
}

resource "aws_iam_role_policy_attachment" "api_key_hash_salt_access_policy_attachment" {
  role       = "${module.apigw_authorizer.lambda_role_name}"
  policy_arn = "${aws_iam_policy.api_key_hash_secret_manage_access_policy.arn}"
}
