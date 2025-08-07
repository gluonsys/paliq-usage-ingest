variable "app_environment" {
  description = "Application environment, e2e, staging , prod"
}

variable "region" {}
variable "billing_schedule_queue_arn" {}

variable "lambda_memory_size" {}
variable "lambda_concurrent_executions" {}
variable "account_id" {}
variable "job_control_table_name" {}
variable "job_control_table_access_policy_arn" {}
variable "usage_bill_creator_post_processing_sqs_policy_arn" {}
variable "usage_bill_creator_post_processing_sqs_queue_name" {}
variable "command_ex_async_sqs_name" {}
variable "command_ex_async_sqs_arn" {}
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


variable "bills_store_bucket_arn" {

}

variable "bills_store_bucket" {

}

variable "bills_store_bucket_put_policy_arn" {

}
