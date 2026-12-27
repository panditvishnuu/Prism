output "vpc_id" {
  description = "ID of the Prism VPC."
  value       = aws_vpc.this.id
}

output "public_subnet_ids" {
  description = "Public subnet IDs, one per availability zone."
  value       = aws_subnet.public[*].id
}

output "private_subnet_ids" {
  description = "Private subnet IDs used by EKS and its managed node group."
  value       = aws_subnet.private[*].id
}

output "ecr_repository_url" {
  description = "Immutable ECR repository URL for the Prism application images."
  value       = aws_ecr_repository.app.repository_url
}

output "eks_cluster_name" {
  description = "Name of the EKS cluster."
  value       = aws_eks_cluster.this.name
}

output "eks_cluster_endpoint" {
  description = "Kubernetes API endpoint for the EKS cluster."
  value       = aws_eks_cluster.this.endpoint
}

output "eks_cluster_certificate_authority_data" {
  description = "Base64-encoded cluster certificate authority data."
  value       = aws_eks_cluster.this.certificate_authority[0].data
  sensitive   = true
}

output "eks_node_role_arn" {
  description = "IAM role assumed by EKS worker nodes, including ECR pull permissions."
  value       = aws_iam_role.nodes.arn
}
