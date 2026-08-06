output "namespace" {
  description = "Namespace where Agent Platform is deployed."
  value       = kubernetes_namespace_v1.agent_platform.metadata[0].name
}

output "api_service_name" {
  description = "ClusterIP service name for the Agent Platform API."
  value       = kubernetes_service_v1.api.metadata[0].name
}

output "api_port_forward_command" {
  description = "Command for local access to the API service."
  value       = "kubectl -n ${kubernetes_namespace_v1.agent_platform.metadata[0].name} port-forward svc/${kubernetes_service_v1.api.metadata[0].name} 8080:80"
}
