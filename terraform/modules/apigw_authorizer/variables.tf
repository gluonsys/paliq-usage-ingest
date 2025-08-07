variable "lambda_function_name" {
  description = "Name of the lambda function"
}

variable "security_group_ids" {
  type = set(string)
  default = []
}

variable "subnet_ids" {
  type = set(string)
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
variable "publish" {
  default = false
}

variable "layers" {
  type = list(string)
  default = []
}

variable "userPoolId" {}
variable "appClientId" {}
variable "adminPoolId" {}
variable "adminAppClientId" {}

variable "app_environment" {
  description = "e2e, staging or prod"
}

variable "region" {
  description = "Region to be deployed in"
}

variable "account_id" {}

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
