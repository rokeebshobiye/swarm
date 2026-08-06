# Deployment

Swarm supports Docker Compose for durable local development and Kubernetes or
Terraform for an existing cluster.

## Build images

The API image contains the API and migration binaries. The worker image contains
the standalone worker and scheduler.

~~~
docker build -f infrastructure/docker/Dockerfile.api -t agent-platform-api:latest .
docker build -f infrastructure/docker/Dockerfile.worker -t agent-platform-worker:latest .
~~~

## Docker Compose

~~~
cp .env.example .env
docker compose up -d --build
docker compose ps
~~~

Compose waits for migrations before starting the API. Use docker compose down to
stop while retaining the Postgres volume; docker compose down -v also deletes the
local database volume.

## Kubernetes manifests

The base manifests create an agent-platform namespace, Postgres/pgvector, Redis,
a migration Job, an API Deployment and Service, and a worker Deployment. API and
worker pods set RUN_EMBEDDED_WORKER=false and wait for migrations. Workspaces are
emptyDir volumes and are ephemeral per pod.

Replace the example Secret with a real secret-management flow before applying.
Do not expose example credentials or deploy with empty API tokens to an untrusted
network.

~~~
kubectl kustomize infrastructure/kubernetes/base
kubectl apply -k infrastructure/kubernetes/base
kubectl wait --for=condition=complete job/agent-platform-migrate \
  --namespace agent-platform --timeout=5m
kubectl rollout status deployment/agent-platform-api --namespace agent-platform
kubectl rollout status deployment/agent-platform-worker --namespace agent-platform
~~~

Base images are agent-platform-api:latest and agent-platform-worker:latest. They
must be available to the cluster or replaced with registry-qualified images
through an overlay or release workflow.

For a later release with the same Job name:

~~~
kubectl delete job agent-platform-migrate --namespace agent-platform --ignore-not-found
kubectl apply -k infrastructure/kubernetes/base
kubectl wait --for=condition=complete job/agent-platform-migrate \
  --namespace agent-platform --timeout=5m
~~~

For local access:

~~~
kubectl -n agent-platform port-forward svc/agent-platform-api 8080:80
~~~

## Terraform

Terraform deploys equivalent Kubernetes resources into an existing cluster. It
does not provision a cloud account, managed services, registry, or cluster.

~~~
cd infrastructure/terraform/local-kubernetes
cp terraform.tfvars.example terraform.tfvars
terraform init
terraform fmt -check -recursive
terraform plan
terraform apply
terraform output -raw api_port_forward_command
~~~

The migration Job waits for completion, and API/worker deployments depend on it.
Set registry-qualified api_image and worker_image values when required. Do not
commit terraform.tfvars.

## Releases

release.yml publishes API and worker images to GHCR for v* tags or manual dispatch.
Manual deployment requires deploy=true, a valid KUBE_CONFIG secret, and a cluster
that can pull the published images. It does not configure ingress, TLS, DNS,
managed services, backups, or image promotion policy.

## Recovery

Inspect workflow events, task runs, artifacts, and audit events when diagnosing a
failed rollout or workflow. Treat current Kubernetes workspace data as disposable.
Keep database backups and restore testing outside this repository baseline.
