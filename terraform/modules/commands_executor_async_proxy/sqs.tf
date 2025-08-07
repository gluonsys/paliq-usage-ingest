resource "aws_sqs_queue" "commands_executor_async_proxy_queue" {
  name                      = "commands-executor-async-proxy-queue-${var.region}-${var.app_environment}"
  message_retention_seconds = 2 * 86400 // 2 days
  visibility_timeout_seconds = 920
  sqs_managed_sse_enabled = false
}