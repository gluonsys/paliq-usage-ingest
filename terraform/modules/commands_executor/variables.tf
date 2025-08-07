variable "app_environment" {
  description = "Application environment, e2e, staging , prod"
}

variable "region" {}

variable "lambda_memory_size" {}
variable "lambda_concurrent_executions" {}
variable "account_id" {}
variable "security_group_ids" {
  type = set(string)
  default = []
}

variable "subnet_ids" {
  type = set(string)
  default = []
}
variable "db_url" {
  type = string
}

variable "db_name" {
  type = string
}

variable "db_password_ssm_store" {
  type = string
}

variable "db_user_name" {
  type = string
  default = "paliq"
}
