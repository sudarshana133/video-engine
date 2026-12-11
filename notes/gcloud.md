# Some useful commands of GCP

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
