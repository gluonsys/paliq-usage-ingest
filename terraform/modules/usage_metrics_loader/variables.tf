variable "metrics_stream_arn" {
  type = string
}
variable "ingestion_bucket_arn" {}
variable "metrics_stream_retention_period" {}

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

variable "aggregation_adhoc_sqs_name" {}
variable "aggregation_adhoc_sqs_arn" {}
variable "aggregation_adhoc_sqs_policy_arn" {}


variable "post_processing_sqs_name" {}
variable "post_processing_sqs_arn" {}
variable "metrics_ingestion_post_processing_sqs_policy_arn" {}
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
  default = 256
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