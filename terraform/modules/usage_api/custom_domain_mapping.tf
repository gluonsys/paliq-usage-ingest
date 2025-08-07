resource "aws_apigatewayv2_api_mapping" "usage_mapping" {
  api_id      = module.usage_apigw.id
  domain_name = local.api_fqdn
  stage       = "$default"
  api_mapping_key = "v1/usage"
}

resource "aws_apigatewayv2_api_mapping" "otpl_receiver_mapping" {
  api_id      = module.usage_apigw.id
  domain_name = local.api_fqdn
  stage       = "$default"
  api_mapping_key = "v1/metrics"
}