variable "kubeconfig_path" {
  description = "Path to kubeconfig used by the Kubernetes provider."
  type        = string
  default     = "~/.kube/config"
}

variable "kube_context" {
  description = "Optional kubeconfig context. Leave null to use the active context."
  type        = string
  default     = null
}

variable "namespace" {
  description = "Kubernetes namespace for Agent Platform."
  type        = string
  default     = "agent-platform"
}

variable "api_image" {
  description = "Container image for the API service."
  type        = string
  default     = "agent-platform-api:latest"
}

variable "worker_image" {
  description = "Container image for the worker service."
  type        = string
  default     = "agent-platform-worker:latest"
}

variable "api_replicas" {
  description = "Number of API replicas."
  type        = number
  default     = 2
}

variable "worker_replicas" {
  description = "Number of worker replicas."
  type        = number
  default     = 2
}

variable "postgres_storage_size" {
  description = "Postgres persistent volume request."
  type        = string
  default     = "10Gi"
}

variable "database_url" {
  description = "Application database URL."
  type        = string
  sensitive   = true
  default     = "postgres://agent_platform:agent_platform@postgres:5432/agent_platform?sslmode=disable"
}

variable "redis_url" {
  description = "Redis queue URL."
  type        = string
  sensitive   = true
  default     = "redis://redis:6379/0"
}

variable "postgres_db" {
  description = "Postgres database name."
  type        = string
  default     = "agent_platform"
}

variable "postgres_user" {
  description = "Postgres username."
  type        = string
  default     = "agent_platform"
}

variable "postgres_password" {
  description = "Postgres password."
  type        = string
  sensitive   = true
  default     = "agent_platform"
}

variable "llm_provider" {
  description = "LLM provider selected by the router."
  type        = string
  default     = "fake"
}

variable "api_admin_tokens" {
  description = "Comma-separated bearer tokens with admin API access."
  type        = string
  sensitive   = true
  default     = ""
}

variable "api_operator_tokens" {
  description = "Comma-separated bearer tokens with operator API access."
  type        = string
  sensitive   = true
  default     = ""
}

variable "api_viewer_tokens" {
  description = "Comma-separated bearer tokens with read-only API access."
  type        = string
  sensitive   = true
  default     = ""
}

variable "github_client" {
  description = "GitHub client implementation."
  type        = string
  default     = "fake"
}

variable "openai_api_key" {
  description = "OpenAI API key."
  type        = string
  sensitive   = true
  default     = ""
}

variable "anthropic_api_key" {
  description = "Anthropic API key."
  type        = string
  sensitive   = true
  default     = ""
}

variable "gemini_api_key" {
  description = "Gemini API key."
  type        = string
  sensitive   = true
  default     = ""
}

variable "github_app_id" {
  description = "GitHub App ID."
  type        = string
  sensitive   = true
  default     = ""
}

variable "github_app_installation_id" {
  description = "GitHub App installation ID."
  type        = string
  sensitive   = true
  default     = ""
}

variable "github_app_private_key" {
  description = "GitHub App private key PEM."
  type        = string
  sensitive   = true
  default     = ""
}

variable "github_webhook_secret" {
  description = "GitHub webhook secret used to verify X-Hub-Signature-256."
  type        = string
  sensitive   = true
  default     = ""
}
