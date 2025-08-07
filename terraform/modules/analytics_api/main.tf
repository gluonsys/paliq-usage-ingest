
locals {
  file_name                   = "../../../build/analytics_api.zip"
  get_monthly_by_customer_key = "POST /get-monthly-by-customer"
  get_monthly_by_service_key  = "POST /get-monthly-by-service"
  get_total_consumption_key   = "POST /get-total-consumption"
  get_usage_patterns_key      = "POST /get-usage-patterns"
  api_fqdn                    = var.app_environment != "prod" ? "api.${var.app_environment}.paliq.io" : "app.api.paliq.io"
  hosting_zone                = "${var.app_environment}.paliq.io"
  api_name                    = "AnalyticsApi"
}



module "analytics_apigw" {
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

module "analytics_api_lambda" {
  source                         = "git@github.com:paliq-io/terraform-modules.git//lambda"
  lambda_function_name           = local.api_name
  account_id                     = var.account_id
  file_name                      = local.file_name
  description                    = var.description
  runtime                        = "provided.al2"
  handler                        = "analytics_api"
  app_environment                = var.app_environment
  region                         = var.primary_region
  security_group_ids             = var.security_group_ids
  subnet_ids                     = var.subnet_ids
  timeout                        = var.timeout
  memory_size                    = var.memory_size
  reserved_concurrent_executions = var.reserved_concurrent_executions
  source_code_hash               = filebase64sha256(local.file_name)
  environment = {
    USAGE_REGION          = var.primary_region
    USAGE_DBURL           = var.db_url
    USAGE_DBNAME          = var.db_name
    USAGE_DBUSER          = var.db_user_name
    USAGE_DBPASSWORDSTORE = var.db_password_ssm_store
    USAGE_DBPORT          = 5432
    USAGE_LOGLEVEL        = "INFO"
  }
}

resource "aws_apigatewayv2_integration" "apigw_lambda_integration" {
  api_id             = module.analytics_apigw.id
  integration_uri    = module.analytics_api_lambda.invoke_arn
  integration_type   = "AWS_PROXY"
  integration_method = "POST"
}

resource "aws_lambda_permission" "apigw_lambda_permission" {
  statement_id  = "AllowExecutionFromAPIGateway"
  action        = "lambda:InvokeFunction"
  function_name = module.analytics_api_lambda.lambda_function_name
  principal     = "apigateway.amazonaws.com"

  source_arn = "${module.analytics_apigw.execution_arn}/*/*"
}

resource "aws_apigatewayv2_route" "get_monthly_by_customer" {
  api_id             = module.analytics_apigw.id
  route_key          = local.get_monthly_by_customer_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}


resource "aws_apigatewayv2_route" "get_monthly_by_service" {
  api_id             = module.analytics_apigw.id
  route_key          = local.get_monthly_by_service_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "get_total_consumption_service" {
  api_id             = module.analytics_apigw.id
  route_key          = local.get_total_consumption_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "get_usage_patterns_service" {
  api_id             = module.analytics_apigw.id
  route_key          = local.get_usage_patterns_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_authorizer" "application_apigw_authorizer" {
  api_id                            = module.analytics_apigw.id
  authorizer_type                   = "REQUEST"
  name                              = "${local.api_name}-authorizer"
  authorizer_payload_format_version = "2.0"
  authorizer_uri                    = var.application_authorizer_uri
  enable_simple_responses           = var.application_authorizer_enable_simple_responses
  authorizer_result_ttl_in_seconds  = 30
  identity_sources                  = ["$request.header.Authorization"]
}

