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

variable "job_control_table_name" {}
variable "job_control_table_access_policy_arn" {}

variable "account_id" {
  type = string
}
variable "security_group_ids" {
  type = set(string)
  default = []
}

variable "subnet_ids" {
  type = set(string)
  default = []
}

variable "app_environment" {
  description = "Application environment, e2e, staging , prod"
}

variable "region" {}

variable "schedule_expression" {}

variable "integrations_back_sweep_window_hrs" {
  default = 4
}