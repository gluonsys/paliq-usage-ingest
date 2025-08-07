variable "primary_region" {}

variable "security_group_ids" {
  type    = set(string)
  default = []
}

variable "subnet_ids" {
  type    = set(string)
  default = []
}

variable "description" {
  default = "Missing Description"
}

variable "memory_size" {
  default = 128
}

variable "timeout" {
}

variable "reserved_concurrent_executions" {

}

variable "layers" {
  type    = list(string)
  default = []
}

variable "app_environment" {
  description = "e2e, staging or prod"
  default     = "e2e"
}

variable "account_id" {}



variable "application_authorizer_uri" {}
variable "application_authorizer_enable_simple_responses" {
  default = false
}
variable "allow_credentials" {
  default = false
}
variable "allow_headers" {}

variable "allow_methods" {}

variable "allow_origins" {}

variable "expose_headers" {default = []}

variable "max_age" {default = 60}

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

variable "bills_store_bucket" {
}

variable "bills_store_bucket_arn" {
}

variable "command_ex_async_sqs_name" {}
variable "command_ex_async_sqs_arn" {}
variable "commands_executor_arn" {}