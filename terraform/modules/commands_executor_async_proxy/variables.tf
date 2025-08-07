variable "app_environment" {
  description = "Application environment, e2e, staging , prod"
}

variable "region" {}
variable "lambda_memory_size" {}
variable "lambda_concurrent_executions" {}
variable "commands_executor_arn" {}
variable "account_id" {}
variable "security_group_ids" {
  type = set(string)
  default = []
}

variable "subnet_ids" {
  type = set(string)
  default = []
}
