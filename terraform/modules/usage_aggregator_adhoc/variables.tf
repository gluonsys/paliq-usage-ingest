variable "app_environment" {
  description = "Application environment, e2e, staging , prod"
}

variable "region" {}

variable "lambda_memory_size" {}
variable "lambda_concurrent_executions" {}
variable "account_id" {}
variable "job_control_table_name" {}
variable "job_control_table_access_policy_arn" {}
variable "usage_aggregator_post_processing_sqs_policy_arn" {}
variable "usage_aggregator_post_processing_sqs_queue_name" {}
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

variable "tsdb_db" {}
variable "tsdb_host" {}
variable "tsdb_user_name" {}
variable "tsdb_password_ssm_store" {}
variable "tsdb_port" {
  default = 5432
}
variable "tsdb_on_rds" {
  default = 0
}

variable "aggregation_schedule_adhoc_queue_policy_arn" {}
variable "aggregation_schedule_adhoc_queue_name" {}
variable "aggregation_schedule_adhoc_queue_arn" {}
variable "max_aggregation_retries" {}