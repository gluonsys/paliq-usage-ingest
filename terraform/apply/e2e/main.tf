locals {
  env             = "e2e"
  primary_region  = "us-west-2"
  failover_region = "us-east-1"
  db_name         = "paliq"
  tsdb_dbname     = "paliq"
  //tsdb_host                       = "54.153.78.35"
  tsdb_host     = "paliq-e2e.cl6kr4vcscuu.us-west-2.rds.amazonaws.com"
  tsdb_username = "paliq"
  tsdb_port     = 5432
  //tsdb_password_store             = "/paliq/tsdb/${local.env}/password"
  tsdb_password_store             = "/paliq/db/password"
  tsdb_onrds                      = 1
  metrics_stream_retention_period = 48
  account_id                      = "044954857744"
  invoice_email_from              = "info@e2e.paliq.io"
}
provider "aws" {
  region = local.primary_region
  assume_role {
    role_arn = "arn:aws:iam::044954857744:role/OrganizationPreProdAccountAccessRole"
  }
}
terraform {
  backend "s3" {
    bucket         = "terraform-usage-ingest"
    key            = "usage-ingest-terraform-key"
    region         = "us-west-2"
    encrypt        = true
    dynamodb_table = "usage-ingest-terraform-lock"
    role_arn       = "arn:aws:iam::044954857744:role/OrganizationPreProdAccountAccessRole"
  }
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = ">= 3.27"
    }
  }
  required_version = ">= 0.14.9"
}

module "access_mgmt_api" {
  source          = "../../modules/access_mgmt_api"
  app_environment = local.env
  primary_region  = local.primary_region
  account_id      = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  timeout                        = 30
  reserved_concurrent_executions = -1
  subnet_ids                     = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids             = [module.imports.paliq_default_security_group_id]
  description                    = "The access mgmt endpoints are all in here."
  application_authorizer_uri     = module.lambda_authorizer.invoke_arn
  allow_credentials              = true
  allow_headers                  = ["authorization", "content-type"]
  allow_methods                  = ["POST", "PUT", "GET", "DELETE"]
  allow_origins                  = ["http://localhost:3000", "https://localhost:3000", "https://app.e2e.paliq.io"]
  max_age                        = 60
  db_name                        = local.db_name
  db_user_name                   = "paliq"
  db_password_ssm_store          = "/paliq/db/password"
  db_url                         = module.imports.paliq_db_connect_url
}

module "analytics_api" {
  source          = "../../modules/analytics_api"
  app_environment = local.env
  primary_region  = local.primary_region
  account_id      = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  timeout                        = 30
  reserved_concurrent_executions = -1
  subnet_ids                     = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids             = [module.imports.paliq_default_security_group_id]
  description                    = "The access mgmt endpoints are all in here."
  application_authorizer_uri     = module.lambda_authorizer.invoke_arn
  allow_credentials              = true
  allow_headers                  = ["authorization", "content-type"]
  allow_methods                  = ["POST", "PUT", "GET", "DELETE"]
  allow_origins                  = ["http://localhost:3000", "https://localhost:3000", "https://app.e2e.paliq.io"]
  max_age                        = 60
  db_name                        = local.db_name
  db_user_name                   = "paliq"
  db_password_ssm_store          = "/paliq/db/password"
  db_url                         = module.imports.paliq_db_connect_url
}

module "lambda_authorizer" {
  source                         = "../../modules/apigw_authorizer"
  lambda_function_name           = "Paliq-Authorizer"
  app_environment                = local.env
  region                         = local.primary_region
  userPoolId                     = module.imports.user_pool_id
  appClientId                    = module.imports.app_client_id
  adminPoolId                    = module.imports.admin_pool_id
  adminAppClientId               = module.imports.admin_app_client_id
  timeout                        = 30
  reserved_concurrent_executions = -1
  description                    = "The Lambda Authorizer used by the API Gateway to authorize authenticated users to specific endpoints."
  account_id                     = local.account_id
  db_name                        = local.db_name
  db_user_name                   = "paliq"
  db_password_ssm_store          = "/paliq/db/password"
  db_url                         = module.imports.paliq_db_connect_url
  subnet_ids                     = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids             = [module.imports.paliq_default_security_group_id]
}

// This is the lambda apigw integration that hosts the usage end points. All the end points hosted here
// need authentication and authorization done via a key.
module "usage_api" {
  source          = "../../modules/usage_api"
  app_environment = local.env
  primary_region  = local.primary_region
  account_id      = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  timeout                                   = 30
  reserved_concurrent_executions            = -1
  subnet_ids                                = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids                        = [module.imports.paliq_default_security_group_id]
  tsdb_db                                   = local.tsdb_dbname
  tsdb_host                                 = local.tsdb_host
  tsdb_port                                 = local.tsdb_port
  tsdb_user_name                            = local.tsdb_username
  tsdb_password_ssm_store                   = local.tsdb_password_store
  tsdb_on_rds                               = local.tsdb_onrds
  metrics_stream_arn                        = module.paliq_kinesis_streams.metrics_stream_arn
  description                               = "The usage endpoints are all in here, including the put-metrics which puts the metrics data in kinesis."
  application_authorizer_uri                = module.lambda_authorizer.invoke_arn
  metrics_stream_name                       = module.paliq_kinesis_streams.metrics_stream_name
  metrics_ingestion_bucket                  = module.metrics_ingestion_bucket.ingestion_bucket
  metrics_ingestion_bucket_put_policy_arn   = module.metrics_ingestion_bucket.ingestion_bucket_put_policy_arn
  customers_ingestion_bucket                = module.customers_ingestion_bucket.ingestion_bucket
  customers_ingestion_bucket_put_policy_arn = module.customers_ingestion_bucket.ingestion_bucket_put_policy_arn
  job_control_table_access_policy_arn       = module.dynamodb_tables.job_control_table_access_policy_arn
  job_control_table_name                    = module.dynamodb_tables.job_control_table_name
  metrics_stream_kinesis_access_policy_arn  = module.paliq_kinesis_streams.metrics_stream_write_policy_arn
  allow_credentials                         = true
  allow_headers                             = ["authorization", "content-type"]
  allow_methods                             = ["POST", "PUT", "GET", "DELETE"]
  allow_origins                             = ["http://localhost:3000", "https://localhost:3000", "https://app.e2e.paliq.io"]
  max_age                                   = 60
  post_processing_sqs_name                  = module.external_communicator.external_communication_sqs_name
  post_processing_sqs_arn                   = module.external_communicator.external_communication_sqs_arn
  db_name                                   = local.db_name
  db_user_name                              = "paliq"
  db_password_ssm_store                     = "/paliq/db/password"
  db_url                                    = module.imports.paliq_db_connect_url
}


module "usage_metrics_loader_lambda" {
  source          = "../../modules/usage_metrics_loader"
  app_environment = local.env
  primary_region  = local.primary_region
  account_id      = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  timeout                                          = 30
  reserved_concurrent_executions                   = -1
  subnet_ids                                       = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids                               = [module.imports.paliq_default_security_group_id]
  tsdb_host                                        = local.tsdb_host
  tsdb_user_name                                   = local.tsdb_username
  tsdb_password_ssm_store                          = local.tsdb_password_store
  tsdb_db                                          = local.tsdb_dbname
  tsdb_port                                        = local.tsdb_port
  tsdb_on_rds                                      = local.tsdb_onrds
  description                                      = "The lambda that loads the metrics from Kinesis into the time series database."
  metrics_stream_arn                               = module.paliq_kinesis_streams.metrics_stream_arn
  metrics_stream_retention_period                  = local.metrics_stream_retention_period
  post_processing_sqs_name                         = module.external_communicator.external_communication_sqs_name
  post_processing_sqs_arn                          = module.external_communicator.external_communication_sqs_arn
  ingestion_bucket_arn                             = module.metrics_ingestion_bucket.ingestion_bucket_arn
  metrics_ingestion_post_processing_sqs_policy_arn = module.external_communicator.external_communication_sqs_policy_arn
  aggregation_adhoc_sqs_name                       = module.usage_aggregation_scheduler.aggregation_adhoc_queue_name
  aggregation_adhoc_sqs_arn                        = module.usage_aggregation_scheduler.aggregation_adhoc_queue_arn
  aggregation_adhoc_sqs_policy_arn                 = module.usage_aggregation_scheduler.aggregation_adhoc_queue_policy_arn
}

module "paliq_kinesis_streams" {
  source                          = "../../modules/kinesis"
  app_environment                 = local.env
  metrics_stream_retention_period = local.metrics_stream_retention_period
  primary_region                  = local.primary_region
}


module "metrics_ingestion_bucket" {
  source          = "../../modules/metrics_ingestion_s3"
  app_environment = local.env
  primary_region  = local.primary_region
}


module "usage_metrics_upload_ingester" {
  source                                           = "../../modules/usage_file_ingester"
  app_environment                                  = local.env
  primary_region                                   = local.primary_region
  lambda_memory_size                               = 128
  ingestion_s3_sns_topic_arn                       = module.metrics_ingestion_bucket.ingestion_notification_sns_topic_arn
  account_id                                       = local.account_id
  subnet_ids                                       = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids                               = [module.imports.paliq_default_security_group_id]
  metrics_stream_name                              = module.paliq_kinesis_streams.metrics_stream_name
  ingestion_bucket                                 = module.metrics_ingestion_bucket.ingestion_bucket
  ingestion_bucket_put_policy_arn                  = module.metrics_ingestion_bucket.ingestion_bucket_put_policy_arn
  job_control_table_access_policy_arn              = module.dynamodb_tables.job_control_table_access_policy_arn
  job_control_table_name                           = module.dynamodb_tables.job_control_table_name
  metrics_stream_kinesis_access_policy_arn         = module.paliq_kinesis_streams.metrics_stream_write_policy_arn
  metrics_stream_arn                               = module.paliq_kinesis_streams.metrics_stream_arn
  post_processing_sqs_arn                          = module.external_communicator.external_communication_sqs_arn
  post_processing_sqs_name                         = module.external_communicator.external_communication_sqs_name
  metrics_ingestion_post_processing_sqs_policy_arn = module.external_communicator.external_communication_sqs_policy_arn
  db_name                                          = local.db_name
  db_user_name                                     = "paliq"
  db_password_ssm_store                            = "/paliq/db/password"
  db_url                                           = module.imports.paliq_db_connect_url
}



module "customers_ingestion_bucket" {
  source          = "../../modules/customers_ingestion_s3"
  app_environment = local.env
  primary_region  = local.primary_region
}


module "customer_upload_ingester" {
  source                                            = "../../modules/customers_ingester"
  app_environment                                   = local.env
  primary_region                                    = local.primary_region
  lambda_memory_size                                = 128
  ingestion_s3_sns_topic_arn                        = module.customers_ingestion_bucket.ingestion_notification_sns_topic_arn
  account_id                                        = local.account_id
  subnet_ids                                        = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids                                = [module.imports.paliq_default_security_group_id]
  ingestion_bucket                                  = module.customers_ingestion_bucket.ingestion_bucket
  ingestion_bucket_put_policy_arn                   = module.customers_ingestion_bucket.ingestion_bucket_put_policy_arn
  job_control_table_access_policy_arn               = module.dynamodb_tables.job_control_table_access_policy_arn
  job_control_table_name                            = module.dynamodb_tables.job_control_table_name
  post_processing_sqs_arn                           = module.external_communicator.external_communication_sqs_arn
  post_processing_sqs_name                          = module.external_communicator.external_communication_sqs_name
  customer_ingestion_post_processing_sqs_policy_arn = module.external_communicator.external_communication_sqs_policy_arn
  db_name                                           = local.db_name
  db_user_name                                      = "paliq"
  db_password_ssm_store                             = "/paliq/db/password"
  db_url                                            = module.imports.paliq_db_connect_url
}


module "dynamodb_tables" {
  source          = "../../modules/dynamodb"
  app_environment = local.env
  primary_region  = local.primary_region
}

module "usage_billing_scheduler" {
  source             = "../../modules/usage_billing_scheduler"
  subnet_ids         = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids = [module.imports.paliq_default_security_group_id]
  app_environment    = local.env
  account_id         = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  region                = local.primary_region
  db_name               = local.db_name
  db_user_name          = "paliq"
  db_password_ssm_store = "/paliq/db/password"
  db_url                = module.imports.paliq_db_connect_url
  schedule_expression   = "rate(1 day)"
}

module "invoice_workflow_scheduler" {
  source             = "../../modules/invoice_workflow_scheduler"
  subnet_ids         = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids = [module.imports.paliq_default_security_group_id]
  app_environment    = local.env
  account_id         = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  region                = local.primary_region
  db_name               = local.db_name
  db_user_name          = "paliq"
  db_password_ssm_store = "/paliq/db/password"
  db_url                = module.imports.paliq_db_connect_url
  schedule_expression   = "rate(1 hour)"
}

module "invoice_workflow" {
  source             = "../../modules/invoice_workflow"
  subnet_ids         = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids = [module.imports.paliq_default_security_group_id]
  app_environment    = local.env
  account_id         = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  region                              = local.primary_region
  db_name                             = local.db_name
  db_user_name                        = "paliq"
  db_password_ssm_store               = "/paliq/db/password"
  db_url                              = module.imports.paliq_db_connect_url
  job_control_table_access_policy_arn = module.dynamodb_tables.job_control_table_access_policy_arn
  job_control_table_name              = module.dynamodb_tables.job_control_table_name
  lambda_concurrent_executions        = -1
  lambda_memory_size                  = 128
  invoice_workflow_schedule_queue_arn = module.invoice_workflow_scheduler.invoice_workflow_schedule_queue_arn
  bills_store_bucket                  = module.bills_store_s3.bills_store_bucket
  bills_store_bucket_arn              = module.bills_store_s3.bills_store_bucket_arn
  bills_store_bucket_put_policy_arn   = module.bills_store_s3.bills_store_bucket_put_policy_arn
  invoice_email_from                  = local.invoice_email_from
}

module "usage_aggregation_scheduler" {
  source             = "../../modules/usage_aggregation_scheduler"
  subnet_ids         = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids = [module.imports.paliq_default_security_group_id]
  app_environment    = local.env
  account_id         = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  region                              = local.primary_region
  db_name                             = local.db_name
  db_user_name                        = "paliq"
  db_password_ssm_store               = "/paliq/db/password"
  db_url                              = module.imports.paliq_db_connect_url
  schedule_expression                 = "rate(1 minute)"
  job_control_table_name              = module.dynamodb_tables.job_control_table_name
  job_control_table_access_policy_arn = module.dynamodb_tables.job_control_table_access_policy_arn
}

module "usage_scheduled_aggregator" {
  source             = "../../modules/usage_aggregator"
  subnet_ids         = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids = [module.imports.paliq_default_security_group_id]
  app_environment    = local.env
  account_id         = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  region                                          = local.primary_region
  db_name                                         = local.db_name
  db_user_name                                    = "paliq"
  db_password_ssm_store                           = "/paliq/db/password"
  db_url                                          = module.imports.paliq_db_connect_url
  tsdb_host                                       = local.tsdb_host
  tsdb_user_name                                  = local.tsdb_username
  tsdb_password_ssm_store                         = local.tsdb_password_store
  tsdb_db                                         = local.tsdb_dbname
  tsdb_port                                       = local.tsdb_port
  tsdb_on_rds                                     = local.tsdb_onrds
  aggregation_schedule_queue_arn                  = module.usage_aggregation_scheduler.aggregation_schedule_queue_arn
  job_control_table_access_policy_arn             = module.dynamodb_tables.job_control_table_access_policy_arn
  job_control_table_name                          = module.dynamodb_tables.job_control_table_name
  lambda_concurrent_executions                    = -1
  lambda_memory_size                              = 512
  usage_aggregator_post_processing_sqs_policy_arn = module.external_communicator.external_communication_sqs_policy_arn
  aggregation_schedule_retry_queue_name           = module.usage_aggregation_scheduler.aggregation_adhoc_queue_name
  aggregation_schedule_retry_queue_policy_arn     = module.usage_aggregation_scheduler.aggregation_adhoc_queue_policy_arn
  usage_aggregator_post_processing_sqs_queue_name = module.external_communicator.external_communication_sqs_name
  reconciliation_scheduler_arn                    = module.reconciliation_scheduler.reconciliation_scheduler_function_arn
}

module "usage_adhoc_aggregator" {
  source             = "../../modules/usage_aggregator_adhoc"
  subnet_ids         = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids = [module.imports.paliq_default_security_group_id]
  app_environment    = local.env
  account_id         = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  region                                          = local.primary_region
  db_name                                         = local.db_name
  db_user_name                                    = "paliq"
  db_password_ssm_store                           = "/paliq/db/password"
  db_url                                          = module.imports.paliq_db_connect_url
  tsdb_host                                       = local.tsdb_host
  tsdb_user_name                                  = local.tsdb_username
  tsdb_password_ssm_store                         = local.tsdb_password_store
  tsdb_db                                         = local.tsdb_dbname
  tsdb_port                                       = local.tsdb_port
  tsdb_on_rds                                     = local.tsdb_onrds
  job_control_table_access_policy_arn             = module.dynamodb_tables.job_control_table_access_policy_arn
  job_control_table_name                          = module.dynamodb_tables.job_control_table_name
  lambda_concurrent_executions                    = -1
  lambda_memory_size                              = 128
  usage_aggregator_post_processing_sqs_policy_arn = module.external_communicator.external_communication_sqs_policy_arn
  aggregation_schedule_adhoc_queue_name           = module.usage_aggregation_scheduler.aggregation_adhoc_queue_name
  aggregation_schedule_adhoc_queue_policy_arn     = module.usage_aggregation_scheduler.aggregation_adhoc_queue_policy_arn
  usage_aggregator_post_processing_sqs_queue_name = module.external_communicator.external_communication_sqs_name
  aggregation_schedule_adhoc_queue_arn            = module.usage_aggregation_scheduler.aggregation_adhoc_queue_arn
  max_aggregation_retries                         = 3
}

module "usage_bill_creator" {
  source             = "../../modules/usage_bill_creator"
  subnet_ids         = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids = [module.imports.paliq_default_security_group_id]
  app_environment    = local.env
  account_id         = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  region                                            = local.primary_region
  db_name                                           = local.db_name
  db_user_name                                      = "paliq"
  db_password_ssm_store                             = "/paliq/db/password"
  db_url                                            = module.imports.paliq_db_connect_url
  job_control_table_access_policy_arn               = module.dynamodb_tables.job_control_table_access_policy_arn
  job_control_table_name                            = module.dynamodb_tables.job_control_table_name
  lambda_concurrent_executions                      = -1
  lambda_memory_size                                = 128
  usage_bill_creator_post_processing_sqs_policy_arn = module.external_communicator.external_communication_sqs_policy_arn
  usage_bill_creator_post_processing_sqs_queue_name = module.external_communicator.external_communication_sqs_name
  billing_schedule_queue_arn                        = module.usage_billing_scheduler.billing_schedule_queue_arn
  bills_store_bucket                                = module.bills_store_s3.bills_store_bucket
  bills_store_bucket_arn                            = module.bills_store_s3.bills_store_bucket_arn
  bills_store_bucket_put_policy_arn                 = module.bills_store_s3.bills_store_bucket_put_policy_arn
  command_ex_async_sqs_arn                          = module.commands_executor_async_proxy.command_sqs_arn
  command_ex_async_sqs_name                         = module.commands_executor_async_proxy.command_sqs_name
}
/*
module "usage_meter_creator_scheduler" {
  source             = "../../modules/usage_meter_creator_scheduler"
  subnet_ids         = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids = [module.imports.paliq_default_security_group_id]
  app_environment    = local.env
  account_id         = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  region                              = local.primary_region
  db_name                             = local.db_name
  db_user_name                        = "paliq"
  db_password_ssm_store               = "/paliq/db/password"
  db_url                              = module.imports.paliq_db_connect_url
  schedule_expression                 = "rate(10 minutes)"
  job_control_table_name              = module.dynamodb_tables.job_control_table_name
  job_control_table_access_policy_arn = module.dynamodb_tables.job_control_table_access_policy_arn
}
*/
module "usage_scheduled_meter_creator" {
  source             = "../../modules/usage_meter_creator"
  subnet_ids         = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids = [module.imports.paliq_default_security_group_id]
  app_environment    = local.env
  account_id         = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  region                              = local.primary_region
  db_name                             = local.db_name
  db_user_name                        = "paliq"
  db_password_ssm_store               = "/paliq/db/password"
  db_url                              = module.imports.paliq_db_connect_url
  tsdb_host                           = local.tsdb_host
  tsdb_user_name                      = local.tsdb_username
  tsdb_password_ssm_store             = local.tsdb_password_store
  tsdb_db                             = local.tsdb_dbname
  tsdb_port                           = local.tsdb_port
  tsdb_on_rds                         = local.tsdb_onrds
  lambda_concurrent_executions        = -1
  lambda_memory_size                  = 512
  schedule_expression                 = "rate(10 minutes)"
  job_control_table_name              = module.dynamodb_tables.job_control_table_name
  job_control_table_access_policy_arn = module.dynamodb_tables.job_control_table_access_policy_arn
}


module "external_communicator" {
  source             = "../../modules/external_communicator"
  subnet_ids         = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids = [module.imports.paliq_default_security_group_id]
  app_environment    = local.env
  account_id         = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  region                              = local.primary_region
  db_name                             = local.db_name
  db_user_name                        = "paliq"
  db_password_ssm_store               = "/paliq/db/password"
  db_url                              = module.imports.paliq_db_connect_url
  job_control_table_access_policy_arn = module.dynamodb_tables.job_control_table_access_policy_arn
  job_control_table_name              = module.dynamodb_tables.job_control_table_name
  lambda_concurrent_executions        = -1
  lambda_memory_size                  = 128
}


// This is the lambda apigw integration that hosts the billing end points. All the end points hosted here
// need authentication and authorization done via a key.
module "billing_api" {
  source          = "../../modules/billing_api"
  app_environment = local.env
  primary_region  = local.primary_region
  account_id      = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  timeout                        = 30
  reserved_concurrent_executions = -1
  subnet_ids                     = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids             = [module.imports.paliq_default_security_group_id]
  description                    = "The billing endpoints are all in here."
  application_authorizer_uri     = module.lambda_authorizer.invoke_arn
  allow_credentials              = true
  allow_headers                  = ["authorization", "content-type"]
  allow_methods                  = ["POST", "PUT", "GET", "DELETE"]
  allow_origins                  = ["http://localhost:3000", "https://localhost:3000", "https://app.e2e.paliq.io"]
  max_age                        = 60
  db_name                        = local.db_name
  db_user_name                   = "paliq"
  db_password_ssm_store          = "/paliq/db/password"
  db_url                         = module.imports.paliq_db_connect_url
  bills_store_bucket_arn         = module.bills_store_s3.bills_store_bucket_arn
  bills_store_bucket             = module.bills_store_s3.bills_store_bucket
  command_ex_async_sqs_name      = module.commands_executor_async_proxy.command_sqs_name
  command_ex_async_sqs_arn       = module.commands_executor_async_proxy.command_sqs_arn
  commands_executor_arn          = module.commands_executor.commands_executor_function_arn
}

module "imports" {
  source          = "../../modules/imported_resources"
  app_environment = local.env
}

module "bills_store_s3" {
  source          = "../../modules/bills_store_s3"
  app_environment = local.env
  primary_region  = local.primary_region
  allowed_origins = ["http://localhost:3000", "https://localhost:3000", "https://app.e2e.paliq.io"]
}

module "integrations_scheduler" {
  source             = "../../modules/integrations_scheduler"
  subnet_ids         = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids = [module.imports.paliq_default_security_group_id]
  app_environment    = local.env
  account_id         = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  region                              = local.primary_region
  db_name                             = local.db_name
  db_user_name                        = "paliq"
  db_password_ssm_store               = "/paliq/db/password"
  db_url                              = module.imports.paliq_db_connect_url
  schedule_expression                 = "rate(1 hour)"
  job_control_table_name              = module.dynamodb_tables.job_control_table_name
  job_control_table_access_policy_arn = module.dynamodb_tables.job_control_table_access_policy_arn
}

module "integrations_retriever" {
  source             = "../../modules/integrations_retriever"
  subnet_ids         = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids = [module.imports.paliq_default_security_group_id]
  app_environment    = local.env
  account_id         = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  region                              = local.primary_region
  db_name                             = local.db_name
  db_user_name                        = "paliq"
  db_password_ssm_store               = "/paliq/db/password"
  db_url                              = module.imports.paliq_db_connect_url
  integrations_schedule_queue_arn     = module.integrations_scheduler.integrations_schedule_queue_arn
  job_control_table_access_policy_arn = module.dynamodb_tables.job_control_table_access_policy_arn
  job_control_table_name              = module.dynamodb_tables.job_control_table_name
  lambda_concurrent_executions        = -1
  lambda_memory_size                  = 512
}

module "integrations_accounts_auto_merger" {
  source             = "../../modules/integrations_accounts_auto_merger"
  subnet_ids         = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids = [module.imports.paliq_default_security_group_id]
  app_environment    = local.env
  account_id         = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  region                                      = local.primary_region
  db_name                                     = local.db_name
  db_user_name                                = "paliq"
  db_password_ssm_store                       = "/paliq/db/password"
  db_url                                      = module.imports.paliq_db_connect_url
  integrations_accounts_auto_merger_queue_arn = module.integrations_retriever.integration_auto_merge_accounts_sqs_arn
  job_control_table_access_policy_arn         = module.dynamodb_tables.job_control_table_access_policy_arn
  job_control_table_name                      = module.dynamodb_tables.job_control_table_name
  lambda_concurrent_executions                = -1
  lambda_memory_size                          = 512
}

module "commands_executor" {
  source             = "../../modules/commands_executor"
  subnet_ids         = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids = [module.imports.paliq_default_security_group_id]
  app_environment    = local.env
  account_id         = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  region                       = local.primary_region
  db_name                      = local.db_name
  db_user_name                 = "paliq"
  db_password_ssm_store        = "/paliq/db/password"
  db_url                       = module.imports.paliq_db_connect_url
  lambda_concurrent_executions = -1
  lambda_memory_size           = 512
}

module "commands_executor_async_proxy" {
  source                = "../../modules/commands_executor_async_proxy"
  subnet_ids            = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids    = [module.imports.paliq_default_security_group_id]
  app_environment       = local.env
  account_id            = local.account_id
  commands_executor_arn = module.commands_executor.commands_executor_function_arn
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  region                       = local.primary_region
  lambda_concurrent_executions = -1
  lambda_memory_size           = 512
}

module "reconciliation_scheduler" {
  source             = "../../modules/reconciliation_scheduler"
  subnet_ids         = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids = [module.imports.paliq_default_security_group_id]
  app_environment    = local.env
  account_id         = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  region                              = local.primary_region
  db_name                             = local.db_name
  db_user_name                        = "paliq"
  db_password_ssm_store               = "/paliq/db/password"
  db_url                              = module.imports.paliq_db_connect_url
  schedule_expression                 = "rate(1 minute)"
  job_control_table_name              = module.dynamodb_tables.job_control_table_name
  job_control_table_access_policy_arn = module.dynamodb_tables.job_control_table_access_policy_arn
}

module "scheduled_reconciliator" {
  source             = "../../modules/reconciliator"
  subnet_ids         = module.imports.paliq_vpc_private_subnet_ids
  security_group_ids = [module.imports.paliq_default_security_group_id]
  app_environment    = local.env
  account_id         = local.account_id
  //TODO Change the region to be passed as a var later when multi region is sorted out.
  region                              = local.primary_region
  db_name                             = local.db_name
  db_user_name                        = "paliq"
  db_password_ssm_store               = "/paliq/db/password"
  db_url                              = module.imports.paliq_db_connect_url
  reconciliation_schedule_queue_arn   = module.reconciliation_scheduler.reconciliation_schedule_queue_arn
  job_control_table_access_policy_arn = module.dynamodb_tables.job_control_table_access_policy_arn
  job_control_table_name              = module.dynamodb_tables.job_control_table_name
  lambda_concurrent_executions        = -1
  lambda_memory_size                  = 512
}