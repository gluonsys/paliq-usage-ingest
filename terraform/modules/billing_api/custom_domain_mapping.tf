resource "aws_apigatewayv2_api_mapping" "billing_mapping" {
  api_id      = module.billing_apigw.id
  domain_name = local.api_fqdn
  stage       = "$default"
  api_mapping_key = "v1/billing"
}


resource "aws_apigatewayv2_api_mapping" "price_comparisons_mapping" {
  api_id      = module.billing_apigw.id
  domain_name = local.api_fqdn
  stage       = "$default"
  api_mapping_key = "v1/plan_comparisons"
}