locals {
  db_instance_identifier = "paliq-${var.app_environment}"
  vpc_name_tag                         = "paliq-${var.app_environment}-vpc"
  vpc_default_security_group_name_tag = "paliq-${var.app_environment}-vpc-default-security-group"
}

data "aws_vpc" "paliq_vpc" {
  filter {
    name   = "tag:Name"
    values = [local.vpc_name_tag]
  }
}
data "aws_subnets" "paliq_vpc_private_subnets" {
  filter {
    name   = "vpc-id"
    values = [data.aws_vpc.paliq_vpc.id]
  }
  tags = {
    Tier = "Private"
  }
}
data "aws_subnet" "paliq_vpc_private_subnet" {
  for_each = toset(data.aws_subnets.paliq_vpc_private_subnets.ids)
  id = each.value
}

output "paliq_vpc_private_subnet_ids" {
  value = [for s in data.aws_subnet.paliq_vpc_private_subnet : s.id]
}
variable "app_environment" {}


data "aws_db_instance" "database" {
  db_instance_identifier = local.db_instance_identifier
}

output "paliq_db_connect_url" {
  value = data.aws_db_instance.database.endpoint
}


data "aws_security_group" "paliq_vpc_default_security_group" {
  filter {
    name   = "tag:Name"
    values = [local.vpc_default_security_group_name_tag]
  }
}

output "paliq_default_security_group_id" {
  value = data.aws_security_group.paliq_vpc_default_security_group.id
}

data "aws_cognito_user_pools" "user_pool" {
  name = "${var.app_environment}-user-pool"
}
data "aws_cognito_user_pools" "admin_pool" {
  name = "${var.app_environment}-paliq-admin-pool"
}

output "user_pool_id" {
  value = tolist(data.aws_cognito_user_pools.user_pool.ids)[0]
}

output "admin_pool_id" {
  value = tolist(data.aws_cognito_user_pools.admin_pool.ids)[0]
}

data "aws_cognito_user_pool_clients" "app_client" {
  user_pool_id = tolist(data.aws_cognito_user_pools.user_pool.ids)[0]
}

data "aws_cognito_user_pool_clients" "admin_app_client" {
  user_pool_id = tolist(data.aws_cognito_user_pools.admin_pool.ids)[0]
}

output "app_client_id" {
  value = tolist(data.aws_cognito_user_pool_clients.app_client.client_ids)[0]
}
output "admin_app_client_id" {
  value = tolist(data.aws_cognito_user_pool_clients.admin_app_client.client_ids)[0]
}



