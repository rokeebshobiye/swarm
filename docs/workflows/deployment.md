# Deployment

Defines the workflow for building, validating, and deploying services.

Database migrations are embedded in the API image and executed separately from
the long-running services. API and worker init containers provide a startup gate,
so application containers cannot start before migrations succeed. The migration
Job provides an explicit deploy-time status and failure signal.

```sh
kubectl delete job agent-platform-migrate --namespace agent-platform --ignore-not-found
kubectl apply -k infrastructure/kubernetes/base
kubectl wait --for=condition=complete job/agent-platform-migrate \
  --namespace agent-platform --timeout=5m
kubectl rollout status deployment/agent-platform-api --namespace agent-platform
kubectl rollout status deployment/agent-platform-worker --namespace agent-platform
```

Terraform enforces this ordering through an explicit dependency on the migration
Job. Docker Compose uses the same runner and waits for it to finish successfully
before starting the API.
