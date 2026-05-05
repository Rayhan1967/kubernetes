output "kubeconfig_path" {
  description = "Path to kubeconfig file"
  value       = kind_cluster.main.kubeconfig_path
}

output "cluster_endpoint" {
  description = "Kubernetes API server endpoint"
  value       = kind_cluster.main.endpoint
}

output "cluster_nodes" {
  description = "List of cluster nodes"
  value       = kind_cluster.main.nodes
}