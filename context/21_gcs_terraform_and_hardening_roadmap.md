# Roadmap: Terraform IaC → GCS (`us-central1`) Migration → Phase 4/5 Hardening

This roadmap captures the next stages after our initial `asia-south1` Cloud Run + AWS Lambda production smoke test.

---

## Stage 1 — Learn Terraform & Move GCP Setup into IaC (`infra/terraform/`)

### 1.1 Learn the Core Concepts

- [ ] Complete [Terraform Get Started — Google Cloud](https://developer.hashicorp.com/terraform/tutorials/gcp-get-started).
- [ ] Read the 4 core language docs:
  - [Resources & Providers](https://developer.hashicorp.com/terraform/language/resources/syntax)
  - [State & Remote Backends](https://developer.hashicorp.com/terraform/language/state)
  - [Input Variables & Outputs](https://developer.hashicorp.com/terraform/language/values)
  - [Import Blocks](https://developer.hashicorp.com/terraform/language/import)

### 1.2 Initialize `infra/terraform/` & Clean Up / Re-provision via `tf`

- [x] Create `infra/terraform/` (keep `*.tfstate*` and `*.tfvars` gitignored, or configure a remote GCS state bucket).
- [x] Define the GCP project resources declaratively:
  - Enabled APIs (`run`, `artifactregistry`, `iam`, `iamcredentials`, `sts`, `secretmanager`, `storage`)
  - Artifact Registry Docker repository + 3-version cleanup policy
  - Secret Manager secret resources (`worker-db-url`, `worker-redis-url`, `worker-s3-access-key` / GCS creds) — **values added manually/out-of-band, never in `.tf` files**
  - Worker runtime Service Account (`video-worker-runtime`) + least-privilege IAM
  - Cloud Run Job (`video-worker`, `tasks=1`, `parallelism=1`, `max_retries=0`, `8Gi`–`16Gi` RAM for 3–4 GB files)
  - AWS-to-GCP Workload Identity Federation (`aws-pool`, `aws-lambda`, `lambda-dispatcher` + `roles/run.invoker`)
  - GitHub Actions CI WIF (`github-pool`, `github-provider`, `github-ci` + `roles/artifactregistry.writer`)
- [x] Practice `terraform import` on existing resources **or** clean up the manual `asia-south1` test resources and run `terraform init` → `terraform plan` → `terraform apply` cleanly into `us-central1`.

---

## Stage 2 — Move Object Storage to GCS (`us-central1` Always Free)

> [!NOTE]
> **Why `us-central1`:** GCS Always Free (**5 GB storage + 100 GB/month worldwide egress**) applies to `us-central1`, `us-east1`, and `us-west1` (not `asia-south1`). Running both Cloud Run `video-worker` and the GCS bucket in `us-central1` keeps storage, worker transfer, compute, and ~50 GB/month streaming at **₹0/month** post-trial.

### 2.1 Provision Bucket & Safety Lifecycle (via Terraform)

- [ ] Create GCS bucket in `us-central1` (Uniform bucket-level access).
- [ ] Add a **GCS Lifecycle Rule** to auto-delete objects older than 1–2 days (safety net so aborted uploads or missed deletes never push storage past the 5 GB free tier).
- [ ] Grant `video-worker-runtime` `roles/storage.objectAdmin` scoped **only** to that bucket.

### 2.2 Storage Integration (`internal/storage/`)

- [ ] **Option A (Minimal change):** Test `internal/storage/s3` against GCS S3-compatible XML endpoint (`https://storage.googleapis.com`) using HMAC keys (check `RequestChecksumCalculationWhenRequired` compatibility with `aws-sdk-go-v2`).
- [ ] **Option B (Cleaner long-term):** Implement `internal/storage/gcs` satisfying `storage.StorageRepository` using `cloud.google.com/go/storage` (uses Cloud Run's `video-worker-runtime` Service Account natively with zero HMAC keys).
- [ ] Update GitHub Actions / Cloud Run Job region to `us-central1` and update Lambda env `GCP_REGION=us-central1`.

### 2.3 Verify with 720p & Large (3–4 GB) Video Tests

- [ ] Test [test1_720p.mp4](file:///Users/sudarshanavsharma/Desktop/Test%20video%20engine/test1_720p.mp4) end-to-end: API → Lambda → `us-central1` Cloud Run → `us-central1` GCS → playback → delete.
- [ ] Test a 3–4 GB movie with `--memory=8Gi` or `16Gi` and verify peak memory/runtime and smooth HLS playback from India.

---

## Stage 3 — Clean Up Retired Resources

- [ ] Remove retired `asia-south1` Cloud Run Job, old Artifact Registry images/repo, and any unused Backblaze B2 / old secrets once `us-central1` is verified.
- [ ] Verify GCP Spend Cap / Budget Alert is updated to cover `us-central1` Cloud Run + GCS.

---

## Stage 4 — Finish Phase 4 & Phase 5 (Retry Backoff + Scheduled Recovery)

- [ ] **Worker retry classification & exit code (`cmd/worker/main.go`):**
  - Classify transient errors (S3/GCS network timeouts, temporary DB errors) as `retryable = true` with exponential backoff, vs. permanent errors (invalid media / corrupt file) as `retryable = false`.
  - Exit nonzero (`os.Exit(1)`) on failed attempts so Cloud Run marks failed executions accurately.
- [ ] **Repository recovery & metrics (`internal/repository/postgres/job_repo.go` & `migrations/`):**
  - Add partial indexes `transcoding_jobs_ready_idx` and `transcoding_jobs_expired_idx` if not yet present.
  - Implement `RecoverExpiredJobs(ctx, batchSize, baseBackoff)` using `FOR UPDATE SKIP LOCKED` to move expired `PROCESSING` leases to `RETRY_PENDING` (or `FAILED` when `attempt_count >= max_attempts`).
  - Implement `CountEligibleJobs(ctx)` returning ready job count and oldest pending age.
- [ ] **Scheduled recovery handler (Phase 5):**
  - Create `cmd/recovery/main.go` calling `RecoverExpiredJobs` + `CountEligibleJobs` and invoking `dispatcher.RunCloudRunJob` in bounded batches (with cooldown/lock to prevent duplicate floods).
  - Provision the recovery Lambda + EventBridge Scheduler rule via Terraform.
