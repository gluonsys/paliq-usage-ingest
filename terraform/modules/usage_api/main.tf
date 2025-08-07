
locals {
  file_name                                = "../../../build/usage_api.zip"
  generate_signed_s3_url_for_metrics_key   = "GET /generate-metrics-upload-url/{file_name}"
  generate_signed_s3_url_for_customers_key = "GET /generate-customers-upload-url/{file_name}"
  get_metrics_in_window_key                = "GET /get-metrics/{meter_group}/{from}/{to}"
  get_events_key                           = "GET /get-events"
  get_upload_job_statuses_key              = "GET /get-upload-job-statuses/{job_type}"
  get_all_usages_key                       = "GET /get-all-usages"
  get_usages_by_customer_key               = "GET /get-usages-by-customer/{customer_id}/{from}"
  post_metrics_key                         = "POST /post-metrics"
  post_otlp_metrics_key                    = "ANY /otlp"
  api_fqdn                                 = var.app_environment != "prod" ? "api.${var.app_environment}.paliq.io" : "app.api.paliq.io"
  hosting_zone                             = "${var.app_environment}.paliq.io"
  api_name                                 = "UsageApi"
}

module "usage_apigw" {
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

module "usage_api_lambda" {
  source                         = "git@github.com:paliq-io/terraform-modules.git//lambda"
  lambda_function_name           = local.api_name
  account_id                     = var.account_id
  file_name                      = local.file_name
  description                    = var.description
  runtime                        = "provided.al2"
  handler                        = "usage_api"
  app_environment                = var.app_environment
  region                         = var.primary_region
  security_group_ids             = var.security_group_ids
  subnet_ids                     = var.subnet_ids
  timeout                        = var.timeout
  memory_size                    = var.memory_size
  reserved_concurrent_executions = var.reserved_concurrent_executions
  source_code_hash               = filebase64sha256(local.file_name)
  environment = {
    USAGE_REGION                   = var.primary_region
    USAGE_TSDBHOST                 = var.tsdb_host
    USAGE_TSDBUSER                 = var.tsdb_user_name
    USAGE_TSDBPASSWORDSTORE        = var.tsdb_password_ssm_store
    USAGE_TSDBDATABASE             = var.tsdb_db
    USAGE_TSDBPORT                 = var.tsdb_port
    USAGE_TSDBONRDS                = var.tsdb_on_rds
    USAGE_METRICSKINESISSTREAM     = var.metrics_stream_name
    USAGE_METRICSINGESTIONBUCKET   = var.metrics_ingestion_bucket
    USAGE_CUSTOMERSINGESTIONBUCKET = var.customers_ingestion_bucket
    USAGE_JOBCONTROLTABLE          = var.job_control_table_name
    USAGE_DBURL                    = var.db_url
    USAGE_DBNAME                   = var.db_name
    USAGE_DBUSER                   = var.db_user_name
    USAGE_DBPASSWORDSTORE          = var.db_password_ssm_store
    USAGE_DBPORT                   = 5432
    USAGE_LOGLEVEL                 = "INFO"

  }
}

resource "aws_apigatewayv2_integration" "apigw_lambda_integration" {
  api_id             = module.usage_apigw.id
  integration_uri    = module.usage_api_lambda.invoke_arn
  integration_type   = "AWS_PROXY"
  integration_method = "POST"
}

resource "aws_lambda_permission" "apigw_lambda_permission" {
  statement_id  = "AllowExecutionFromAPIGateway"
  action        = "lambda:InvokeFunction"
  function_name = module.usage_api_lambda.lambda_function_name
  principal     = "apigateway.amazonaws.com"

  source_arn = "${module.usage_apigw.execution_arn}/*/*"
}
resource "aws_apigatewayv2_route" "get_all_usages" {
  api_id             = module.usage_apigw.id
  route_key          = local.get_all_usages_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "get_usages_by_customer" {
  api_id             = module.usage_apigw.id
  route_key          = local.get_usages_by_customer_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "get_signed_s3_url_for_metrics" {
  api_id             = module.usage_apigw.id
  route_key          = local.generate_signed_s3_url_for_metrics_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "get_signed_s3_url_for_customers" {
  api_id             = module.usage_apigw.id
  route_key          = local.generate_signed_s3_url_for_customers_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "get_upload_job_statuses" {
  api_id             = module.usage_apigw.id
  route_key          = local.get_upload_job_statuses_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}


resource "aws_apigatewayv2_route" "get_metrics_in_window" {
  api_id             = module.usage_apigw.id
  route_key          = local.get_metrics_in_window_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "get_events" {
  api_id             = module.usage_apigw.id
  route_key          = local.get_events_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "post-metrics" {
  api_id             = module.usage_apigw.id
  route_key          = local.post_metrics_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "post-otlp-metrics" {
  api_id             = module.usage_apigw.id
  route_key          = local.post_otlp_metrics_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}


resource "aws_apigatewayv2_authorizer" "application_apigw_authorizer" {
  api_id                            = module.usage_apigw.id
  authorizer_type                   = "REQUEST"
  name                              = "${local.api_name}-authorizer"
  authorizer_payload_format_version = "2.0"
  authorizer_uri                    = var.application_authorizer_uri
  enable_simple_responses           = var.application_authorizer_enable_simple_responses
  authorizer_result_ttl_in_seconds  = 30
  identity_sources                  = ["$request.header.Authorization"]

}

resource "aws_iam_role_policy_attachment" "metrics_loader_kinesis_policy_attachment" {
  role       = module.usage_api_lambda.lambda_role_name
  policy_arn = var.metrics_stream_kinesis_access_policy_arn
}


resource "aws_iam_role_policy_attachment" "metrics_ingestion_bucket_put_policy_attachment" {
  role       = module.usage_api_lambda.lambda_role_name
  policy_arn = var.metrics_ingestion_bucket_put_policy_arn
}

resource "aws_iam_role_policy_attachment" "customers_ingestion_bucket_put_policy_attachment" {
  role       = module.usage_api_lambda.lambda_role_name
  policy_arn = var.customers_ingestion_bucket_put_policy_arn
}


resource "aws_iam_role_policy_attachment" "job_control_table_access_policy_attachment" {
  role       = module.usage_api_lambda.lambda_role_name
  policy_arn = var.job_control_table_access_policy_arn
}