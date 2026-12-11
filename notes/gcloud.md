# Some useful commands of GCP to connect github and gcp

1. To login to gcp use this

```bash
  gcloud auth login
```

2. To check projects list in an account use

```bash
gcloud projects list
```

3. To enables services

```bash
gcloud services enable run.googleapis.com artifactregistry.googleapis.com iam.googleapis.com   iamcredentials.googleapis.com sts.googleapis.com
```

4. To check the services availabe

```bash
gcloud services list
```

5. To create artifactory

```bash
gcloud artifacts repositories create video-engine --repository-format=docker --location=asia-south1 --description="Video Engine worker images"
```

### Creating IAM for github actions

#### 1. Create the CI service account

```bash
gcloud iam service-accounts create <NAME> \
--project=<PROJECT_ID> \
--display-name='<DISPLAY_NAME>'
```

#### 2. Grant Artifact Registry writer scoped only to the video-engine repo

```bash
gcloud artifacts repositories add-iam-policy-binding <name> \
--project=<PROJECT_ID> \
--location="asia-south1" \
# Grab this account email from iam portal
# iam user id would be in format <iam_name>@<project_name>.iam.gserviceaccount.com
--member="serviceAccount:<IAM_USER>" \
--role="roles/artifactregistry.writer"
```

#### 3. Create the Workload Identity Pool

```bash
gcloud iam workload-identity-pools create <name> \
--project=<PROJECT_ID> \
--location="global" \
--display-name=<name>
```

#### 4. Create the GitHub OIDC provider (restricted to your repo only)

```bash
gcloud iam workload-identity-pools providers create-oidc <name> \
--project=<PROJECT_ID> \
--location="global" \
--workload-identity-pool=<pool_name> \
--display-name=<name> \
--issuer-uri="https://token.actions.githubusercontent.com" \
--attribute-mapping="google.subject=assertion.sub,attribute.actor=assertion.actor,attribute.repository=assertion.repository" \
--attribute-condition="assertion.repository=='sudarshana133/video-engine'"
```

#### 5. Allow your GitHub repo to impersonate github-ci

```bash
# Grab the iam user from iam portal
# iam user id would be in format <iam_name>@<project_name>.iam.gserviceaccount.com
gcloud iam service-accounts add-iam-policy-binding "<IAM_USER>" \
--role="roles/iam.workloadIdentityUser" \
# Get the project number from gcloud project list
# github-pool is the name of the workload identity created earlier
--member="principalSet://iam.googleapis.com/projects/<project_number>/locations/global/workloadIdentityPools/github-pool/attribute.repository/sudarshana133/video-engine"
```

# Commands to setup cloud run jobs

#### 1. Creaste dedicated worker runtime Service account

```bash
gcloud iam service-accounts create <name> \
--project=<PROJECT_ID> \
--display-name=<DISPLAY_NAME>
```

#### 2. Enable secret manager api

```bash
gcloud services enable secretmanager.googleapis.com \
--project=<PROJECT_ID>
```

#### 3. Create secrets

```bash
printf '%s' '<YOUR_PROD_DB_URL>' | gcloud secrets create <key_name> --project=<PROJECT_ID> --data-file=-
```

#### 4. Grant video-worker-runtime read access only to 4 secrets

```bash
gcloud secrets add-iam-policy-binding <key> \
--project=<PROJECT_ID> \
# grabbing IAM_USER ID mentioned above in page
--member="serviceAccount:<IAM_USER>"
--role="roles/secretmanager.secretAccessor"
```

#### 5. Create the cloud run job

```bash
gcloud run jobs create video-worker \
--project=<PROJECT_ID> \
--region="asia-south1" \
--image="<IMAGE_NAME>" \
--service-account="<IAM_USER_EMAIL>" \
--tasks=1 \
--parallelism=1 \
--max-retries=0 \
--cpu=4 \
--memory=4Gi \
--task-timeout=1800s \
# Non secrets for running the worker container
--set-env-vars="ENV=production,AWS_DEFAULT_REGION=<YOUR_B2_REGION>,AWS_BUCKET=<YOUR_B2_BUCKET>,AWS_S3_ENDPOINT=<YOUR_B2_S3_ENDPOINT>" \
--set-secrets="DB_URL=worker-db-url:latest,REDIS_URL=worker-redis-url:latest,AWS_S3_ACCESS_KEY_ID=worker-s3-access-key:latest,AWS_S3_SECRET_ACCESS_KEY=worker-s3-secret-key:latest"
```

#### 6. To run a cloud run job

```bash
gcloud run jobs execute <NAME> \
--project=<PROJECT_ID> \
--region="asia-south1" \
--wait
```

# Setting up auth for lambda in gcp

#### 1. Create the dispatcher GCP Service account

```bash
gcloud iam service-accounts create <NAME> \
--project=<PROJECT_ID> \
--display-name="<NAME>"
```

#### 2. Grant Run job permission scoped ONLY to video-worker Cloud Run job

```bash
gcloud run jobs add-iam-policy-binding <cloud_run_job> \
--project=<PROJECT_ID> \
--region="asia-south1" \
--member="serviceAccount:<LAMBDA_IAM_USER>" \
--role="roles/run.invoker"
```

#### 3. Create the AWS Workload Identity Pool

```bash
gcloud iam workload-identity-pools create <name> \
--project=<PROJECT_ID> \
--location="global" \
--display-name=<name>
```

#### 4. Create the AWS provider (restricted to only Lambda's IAM role only)

```bash
gcloud iam workload-identity-pools providers create-aws "<NAME>" \
--project="<PROJECT_ID>" \
--location="global" \
--workload-identity-pool=<pool_name> \
--account-id="AWS_ACCOUNT_ID" \
--attribute-mapping="google.subject=assertion.arn,attribute.aws_role=assertion.arn.extract('assumed-role/{role}/')" \
--attribute-condition="assertion.arn.startsWith('arn:aws:sts::<AWS_ACCOUNT_ID>:assumed-role/<LAMBDA_ROLE_NAME>/')"
```

#### 5. Allow that AWS lambda role to impersonte lambda-dispatcher

```bash
gcloud iam service-accounts add-iam-policy-binding "<LAMBDA_IAM_USER>" \
--project=<PROJECT_ID> \
--role="roles/iam.workloadIdentityUser" \
--member="principalSet://iam.googleapis.com/projects/<project_number>/locations/global/workloadIdentityPools/aws-pool/attribute.aws_role/<LAMBDA_ROLE_NAME>"
```

#### 6. Generate the non-secret WIF config JSON for dispatcher.zip

```bash
gcloud iam worker-identity-pools <NAME> \
"projects/<project_number>/locations/global/workloadIdentityPools/aws-pool/providers/aws-lambda" \
--service-account="<LAMBDA_IAM_USER>" \
--aws \
--output-file="build/gcp-wif-config.json"
```
