variable "metrics_stream_arn" {
  type = string
}
#variable "domain" {}
variable "metrics_stream_name" {
  type = string
}

#variable "tags" {
#  type = map(string)
#}

#variable "health_check_path" {
#  type = string
#}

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


variable "metrics_ingestion_bucket" {}

variable "metrics_ingestion_bucket_put_policy_arn" {}

variable "customers_ingestion_bucket" {}

variable "customers_ingestion_bucket_put_policy_arn" {}


variable "job_control_table_access_policy_arn"{}

variable "job_control_table_name" {}
variable "metrics_stream_kinesis_access_policy_arn" {}
variable "allow_credentials" {
  default = false
}
variable "allow_headers" {}

variable "allow_methods" {}

variable "allow_origins" {}

variable "expose_headers" {default = []}

variable "max_age" {default = 60}

variable "post_processing_sqs_name" {}
variable "post_processing_sqs_arn" {}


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

