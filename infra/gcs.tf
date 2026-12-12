resource "google_storage_bucket" "stillroom-storage" {
  project                     = var.gcp_project
  location                    = var.gcp_region
  name                        = var.gcs_bucket
  uniform_bucket_level_access = true

  cors {
    origin          = tolist(var.gcs_bucket_origins)
    method          = ["GET", "HEAD", "PUT", "POST", "OPTIONS"]
    response_header = ["Content-Type", "ETag", "Range", "Accept-Ranges"]
    max_age_seconds = 3600
  }

  lifecycle_rule {
    action {
      type = "Delete"
    }

    condition {
      age = 3
    }
  }
}

resource "google_storage_bucket_iam_member" "stillroom_worker_access" {
  bucket = google_storage_bucket.stillroom-storage.name
  role   = "roles/storage.objectAdmin"
  member = google_service_account.video-worker-runtime.member
}
