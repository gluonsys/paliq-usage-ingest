
locals {
  file_name              = "../../../build/access_mgmt_api.zip"
  get_api_keys_key       = "GET /get-api-keys"
  generate_api_key_key   = "POST /generate-api-key"
  delete_api_key_key     = "DELETE /delete-api-key/{key_id}"
  set_api_key_status_key = "PUT /set-api-key-status/{key_id}/{status}"
  api_fqdn               = var.app_environment != "prod" ? "api.${var.app_environment}.paliq.io" : "app.api.paliq.io"
  hosting_zone           = "${var.app_environment}.paliq.io"
  api_name               = "AccessMgmtApi"
}



module "access_mgmt_apigw" {
  source                       = "git@github.com:paliq-io/terraform-modules.git//apigw"
  is_websocket                 = false
  name                         = local.api_name
  cloudwatch_retention_in_days = 1
  allow_credentials            = var.allow_credentials
  allow_headers                = var.allow_headers
  allow_methods                = var.allow_methods
  allow_origins                = var.allow_origins
  expose_headers               = var.expose_headers
  max_age                      = var.max_age
}

module "access_mgmt_api_lambda" {
  source                         = "git@github.com:paliq-io/terraform-modules.git//lambda"
  lambda_function_name           = local.api_name
  account_id                     = var.account_id
  file_name                      = local.file_name
  description                    = var.description
  runtime                        = "provided.al2"
  handler                        = "access_mgmt_api"
  app_environment                = var.app_environment
  region                         = var.primary_region
  security_group_ids             = var.security_group_ids
  subnet_ids                     = var.subnet_ids
  timeout                        = var.timeout
  memory_size                    = var.memory_size
  reserved_concurrent_executions = var.reserved_concurrent_executions
  source_code_hash               = filebase64sha256(local.file_name)
  environment = {
    USAGE_REGION               = var.primary_region
    USAGE_DBURL                = var.db_url
    USAGE_DBNAME               = var.db_name
    USAGE_DBUSER               = var.db_user_name
    USAGE_DBPASSWORDSTORE      = var.db_password_ssm_store
    USAGE_DBPORT               = 5432
    USAGE_LOGLEVEL             = "INFO"
    USAGE_READONLYPOLICYNAME   = "${var.app_environment}-application-user-read-only"
    USAGE_ALLOWWRITEPOLICYNAME = "${var.app_environment}-application-user-write-authorized"
    USAGE_APIKEYSECRET         = "${var.app_environment}/apiKeys/salt"
    USAHE_HASHSALT             = "hash_salt"
  }
}

resource "aws_apigatewayv2_integration" "apigw_lambda_integration" {
  api_id             = module.access_mgmt_apigw.id
  integration_uri    = module.access_mgmt_api_lambda.invoke_arn
  integration_type   = "AWS_PROXY"
  integration_method = "POST"
}

resource "aws_lambda_permission" "apigw_lambda_permission" {
  statement_id  = "AllowExecutionFromAPIGateway"
  action        = "lambda:InvokeFunction"
  function_name = module.access_mgmt_api_lambda.lambda_function_name
  principal     = "apigateway.amazonaws.com"

  source_arn = "${module.access_mgmt_apigw.execution_arn}/*/*"
}
resource "aws_apigatewayv2_route" "generate_api_key" {
  api_id             = module.access_mgmt_apigw.id
  route_key          = local.generate_api_key_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "set_api_key_status" {
  api_id             = module.access_mgmt_apigw.id
  route_key          = local.set_api_key_status_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}


resource "aws_apigatewayv2_route" "delete_api_key" {
  api_id             = module.access_mgmt_apigw.id
  route_key          = local.delete_api_key_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "get_api_keys" {
  api_id             = module.access_mgmt_apigw.id
  route_key          = local.get_api_keys_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}


resource "aws_apigatewayv2_authorizer" "application_apigw_authorizer" {
  api_id                            = module.access_mgmt_apigw.id
  authorizer_type                   = "REQUEST"
  name                              = "${local.api_name}-authorizer"
  authorizer_payload_format_version = "2.0"
  authorizer_uri                    = var.application_authorizer_uri
  enable_simple_responses           = var.application_authorizer_enable_simple_responses
  authorizer_result_ttl_in_seconds  = 30
  identity_sources                  = ["$request.header.Authorization"]
}

resource "aws_iam_role_policy_attachment" "api_key_hash_salt_access_policy_attachment" {
  role       = "${module.access_mgmt_api_lambda.lambda_role_name}"
  policy_arn = "${aws_iam_policy.api_key_hash_secret_manage_access_policy.arn}"
}
