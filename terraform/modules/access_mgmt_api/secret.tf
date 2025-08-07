data "aws_secretsmanager_secret" "api_key_hash_salt_store_secret" {
  name = "${var.app_environment}/apiKeys/salt"
}

data "aws_secretsmanager_secret_version" "api_key_hash_salt_store_secret_version" {
  secret_id = data.aws_secretsmanager_secret.api_key_hash_salt_store_secret.id
}

