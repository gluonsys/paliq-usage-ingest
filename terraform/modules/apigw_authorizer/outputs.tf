output "invoke_arn" {
  value = module.apigw_authorizer.invoke_arn
}

output "function_name" {
  value = module.apigw_authorizer.lambda_function_name
}