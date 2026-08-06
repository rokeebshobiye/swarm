# Agent Platform local Kubernetes Terraform

This Terraform stack deploys Agent Platform into an existing Kubernetes cluster using the Kubernetes provider. It does not create cloud infrastructure.

Use it for repeatable local or shared-cluster deployment after container images exist.

```sh
cd infrastructure/terraform/local-kubernetes
cp terraform.tfvars.example terraform.tfvars
terraform init
terraform plan
terraform apply
```

For local access:

```sh
terraform output -raw api_port_forward_command
```

Secrets are Terraform variables marked sensitive. Do not commit a filled `terraform.tfvars`.
