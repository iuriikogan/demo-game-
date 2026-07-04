variable "project_id" {
  description = "GCP Project ID"
  type        = string
  default     = "pacanelegpt-prod-01"
}

variable "region" {
  description = "GCP Region"
  type        = string
  default     = "europe-west3"
}

variable "environment" {
  description = "Deployment environment (dev, staging, prod)"
  type        = string
  default     = "prod"
}

variable "service_name" {
  description = "Service name identifier"
  type        = string
  default     = "pacanelegpt-backend"
}

variable "cost_center" {
  description = "Cost allocation center"
  type        = string
  default     = "gaming-analytics"
}

variable "owner" {
  description = "Owner entity"
  type        = string
  default     = "customer-engineering"
}
