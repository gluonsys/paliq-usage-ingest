resource "aws_apigatewayv2_api_mapping" "access_mgmt_mapping" {
  api_id      = module.access_mgmt_apigw.id
  domain_name = local.api_fqdn
  stage       = "$default"
  api_mapping_key = "v1/access_mgmt"
}
