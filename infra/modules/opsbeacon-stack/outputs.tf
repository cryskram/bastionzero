output "vpc_id" {
  value = module.network.vpc_id
}

output "subnet_ids" {
  value = module.network.subnet_ids
}

output "alerts_queue_url" {
  value = aws_sqs_queue.alerts.url
}

output "artifacts_bucket" {
  value = aws_s3_bucket.artifacts.bucket
}

output "webhook_token" {
  value     = random_password.webhook.result
  sensitive = true
}
