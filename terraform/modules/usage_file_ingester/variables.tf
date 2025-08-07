variable "app_environment" {}
variable "primary_region" {}
variable "lambda_memory_size" {default = 128}
variable "ingestion_s3_sns_topic_arn" {}
variable "lambda_concurrent_executions" {default = -1}
variable "account_id" {}
variable "ingestion_bucket_put_policy_arn" {}
variable "job_control_table_access_policy_arn"{}
variable "job_control_table_name" {}
variable "metrics_stream_arn" {
  type = string
}
#variable "domain" {}
variable "metrics_stream_name" {
  type = string
}
variable "ingestion_bucket" {}
variable "metrics_stream_kinesis_access_policy_arn" {}
variable "max_chunk_bytes" {
  default = 500000
}
variable "max_chunk_workers_size" {
  default = 20
}
variable "max_job_time_over_seconds" {
  default = 480
}
variable "max_metrics_in_request" {
  default = 200
}

variable "post_processing_sqs_name" {}
variable "post_processing_sqs_arn" {}
variable "metrics_ingestion_post_processing_sqs_policy_arn" {}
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
variable "security_group_ids" {
  type = set(string)
  default = []
}

variable "subnet_ids" {
  type = set(string)
  default = []
}