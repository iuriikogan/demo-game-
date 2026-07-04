output "cloud_run_service_url" {
  description = "Public HTTP endpoint URL of the Cloud Run backend service"
  value       = google_cloud_run_v2_service.backend_service.uri
}

output "service_account_email" {
  description = "IAM Service Account email dedicated to the backend"
  value       = google_service_account.backend_sa.email
}

output "secret_manager_secret_id" {
  description = "Resource ID of the GCP Secret Manager Secret"
  value       = google_secret_manager_secret.api_secret.id
}
