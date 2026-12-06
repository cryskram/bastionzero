variable "environment" {
  type = string
  validation {
    condition     = contains(["staging", "production"], var.environment)
    error_message = "environment must be staging or production"
  }
}

variable "region" {
  type    = string
  default = "us-east-1"
}

variable "vpc_cidr" {
  type = string
}

variable "subnets" {
  description = "subnet name = cidr + az"
  type = map(object({
    cidr = string
    az   = string
  }))
}

variable "web_ingress" {
  description = "port = cidr allowed to reach security group"
  type        = map(string)
}

variable "alert_retention_seconds" {
  type    = number
  default = 345600

  validation {
    condition     = var.alert_retention_seconds >= 60 && var.alert_retention_seconds <= 1209600
    error_message = "sqs retention must be between 60 seconds and 14 days"
  }
}
