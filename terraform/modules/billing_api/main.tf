
locals {
  file_name                         = "../../../build/billing_api.zip"
  get_summary_bills_key             = "GET /get-summary-bills/{from}/{to}"
  get_bill_detail_key               = "GET /get-bill-detail/{bill_id}"
  get_latest_bill_key               = "GET /get-latest-bill/{customer_id}/{plan_id}"
  set_billing_schedule_key          = "PUT /set-billing-schedule/{customer_id}/{plan_id}"
  set_billing_schedule_internal_key = "PUT /internal/set-billing-schedule/{customer_id}/{plan_id}"
  get_billing_schedule_key          = "GET /get-billing-schedule/{plan_id}"
  show_plan_comparisons_key         = "POST /show-customers-plans-comparisons"
  get_bill_pdf_presigned_url_key    = "GET /get-bill-pdf-presigned-url/{bill_id}"
  terminate_plan_key                = "PUT /terminate-plan/{plan_id}"
  approve_bill_key                  = "PUT /approve-bill/{bill_id}"
  setup-payment-webhook_key         = "PUT /setup-payment-webhook/{integration}"
  api_fqdn                          = var.app_environment != "prod" ? "api.${var.app_environment}.paliq.io" : "app.api.paliq.io"
  hosting_zone                      = "${var.app_environment}.paliq.io"
  api_name                          = "BillingApi"
}

module "billing_apigw" {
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

module "billing_api_lambda" {
  source                         = "git@github.com:paliq-io/terraform-modules.git//lambda"
  lambda_function_name           = local.api_name
  account_id                     = var.account_id
  file_name                      = local.file_name
  description                    = var.description
  runtime                        = "provided.al2"
  handler                        = "billing_api"
  app_environment                = var.app_environment
  region                         = var.primary_region
  security_group_ids             = var.security_group_ids
  subnet_ids                     = var.subnet_ids
  timeout                        = var.timeout
  memory_size                    = var.memory_size
  reserved_concurrent_executions = var.reserved_concurrent_executions
  source_code_hash               = filebase64sha256(local.file_name)
  environment = {
    USAGE_REGION           = var.primary_region
    USAGE_DBURL            = var.db_url
    USAGE_DBNAME           = var.db_name
    USAGE_DBUSER           = var.db_user_name
    USAGE_DBPASSWORDSTORE  = var.db_password_ssm_store
    USAGE_DBPORT           = 5432
    USAGE_LOGLEVEL         = "INFO"
    USAGE_BILLSSTOREBUCKET = var.bills_store_bucket
    USAGE_COMMANDEXASYNCSQSNAME = var.command_ex_async_sqs_name
    USAGE_EXECUTORLAMBDAARN = var.commands_executor_arn
  }
}

resource "aws_apigatewayv2_integration" "apigw_lambda_integration" {
  api_id             = module.billing_apigw.id
  integration_uri    = module.billing_api_lambda.invoke_arn
  integration_type   = "AWS_PROXY"
  integration_method = "POST"
}

resource "aws_lambda_permission" "apigw_lambda_permission" {
  statement_id  = "AllowExecutionFromAPIGateway"
  action        = "lambda:InvokeFunction"
  function_name = module.billing_api_lambda.lambda_function_name
  principal     = "apigateway.amazonaws.com"

  source_arn = "${module.billing_apigw.execution_arn}/*/*"
}
resource "aws_apigatewayv2_route" "get_summary_bills" {
  api_id             = module.billing_apigw.id
  route_key          = local.get_summary_bills_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "get_summary_bills_internal" {
  api_id             = module.billing_apigw.id
  route_key          = local.set_billing_schedule_internal_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorization_type = "AWS_IAM"
}


resource "aws_apigatewayv2_route" "get_latest_bill" {
  api_id             = module.billing_apigw.id
  route_key          = local.get_latest_bill_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "show_plan_comparisons" {
  api_id             = module.billing_apigw.id
  route_key          = local.show_plan_comparisons_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}


resource "aws_apigatewayv2_route" "get_bill_details" {
  api_id             = module.billing_apigw.id
  route_key          = local.get_bill_detail_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "approve_bill" {
  api_id             = module.billing_apigw.id
  route_key          = local.approve_bill_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}



resource "aws_apigatewayv2_authorizer" "application_apigw_authorizer" {
  api_id                            = module.billing_apigw.id
  authorizer_type                   = "REQUEST"
  name                              = "${local.api_name}-authorizer"
  authorizer_payload_format_version = "2.0"
  authorizer_uri                    = var.application_authorizer_uri
  enable_simple_responses           = var.application_authorizer_enable_simple_responses
  authorizer_result_ttl_in_seconds  = 30
  identity_sources                  = ["$request.header.Authorization"]
}


// This route is only meant to be called by paliq backend apis. Its accessible to
// a certain iam account ( the one that the backend apis are deployed on), from within
// a vpc ( the vpc of the paliq backend). AWS requires it be called using a v4 signer.
resource "aws_apigatewayv2_route" "set_billing_schedule" {
  api_id             = module.billing_apigw.id
  route_key          = local.set_billing_schedule_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "get_billing_schedule" {
  api_id             = module.billing_apigw.id
  route_key          = local.get_billing_schedule_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "get_bill_pdf_presigned_url" {
  api_id             = module.billing_apigw.id
  route_key          = local.get_bill_pdf_presigned_url_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "terminate_plan" {
  api_id             = module.billing_apigw.id
  route_key          = local.terminate_plan_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_apigatewayv2_route" "setup_payment_webhook" {
  api_id             = module.billing_apigw.id
  route_key          = local.setup-payment-webhook_key
  target             = "integrations/${aws_apigatewayv2_integration.apigw_lambda_integration.id}"
  authorizer_id      = aws_apigatewayv2_authorizer.application_apigw_authorizer.id
  authorization_type = "CUSTOM"
}

resource "aws_iam_role_policy_attachment" "bills_store_bucket_get_policy_attachment" {
  role       = module.billing_api_lambda.lambda_role_name
  policy_arn = aws_iam_policy.s3_get_policy.arn
}

resource "aws_iam_role_policy_attachment" "command_ex_sync_send_policy_attachment" {
  role       = module.billing_api_lambda.lambda_role_name
  policy_arn = aws_iam_policy.command_ex_async_sqs_send_policy.arn
}

resource "aws_iam_role_policy_attachment" "lambda_invoke_policy" {
  role       = module.billing_api_lambda.lambda_role_name
  policy_arn = aws_iam_policy.lambda_invoke_policy.arn
}
