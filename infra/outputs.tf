output "artifact_registry_url" {
  description = "Docker repository URI for video-worker"
  value       = "${var.gcp_region}-docker.pkg.dev/${var.gcp_project}/${google_artifact_registry_repository.video-engine.repository_id}"
}

output "github_wif_provider" {
  description = "Workload Identity Provider resource name for GitHub Actions"
  value       = google_iam_workload_identity_pool_provider.github-provider.name
}

output "github_ci_service_account" {
  description = "Service account email for GitHub Actions"
  value       = google_service_account.github-ci.email
}

output "lambda_wif_cred_config_command" {
  description = "Run this after terraform apply to generate build/gcp-wif-config.json"
  value       = "gcloud iam workload-identity-pools create-cred-config \"${google_iam_workload_identity_pool_provider.aws-provider.name}\" --service-account=\"${google_service_account.lambda.email}\" --aws --output-file=\"build/gcp-wif-config.json\""
}
