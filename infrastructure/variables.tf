variable "aws_region" {
  description = "AWS region for the Prism infrastructure."
  type        = string
  default     = "ap-south-1"
}

variable "name" {
  description = "Prefix for AWS resource names."
  type        = string
  default     = "prism"

  validation {
    condition     = can(regex("^[a-z][a-z0-9-]{1,19}$", var.name))
    error_message = "name must start with a lowercase letter and contain 2-20 lowercase letters, digits, or hyphens."
  }
}

variable "vpc_cidr" {
  description = "IPv4 CIDR block for the VPC."
  type        = string
  default     = "10.40.0.0/16"

  validation {
    condition = can(regex(
      "^([0-9]{1,3}\\.){3}[0-9]{1,3}/(1[6-9]|2[0-4])$",
      var.vpc_cidr
    )) && can(cidrnetmask(var.vpc_cidr))
    error_message = "vpc_cidr must be a valid IPv4 CIDR with a prefix between /16 and /24."
  }
}

variable "availability_zone_count" {
  description = "Number of availability zones used for public and private subnets."
  type        = number
  default     = 2

  validation {
    condition = (
      var.availability_zone_count >= 2 &&
      var.availability_zone_count <= 3 &&
      var.availability_zone_count == floor(var.availability_zone_count)
    )
    error_message = "availability_zone_count must be 2 or 3."
  }
}

variable "single_nat_gateway" {
  description = "Use one NAT gateway to reduce cost, or one per AZ for AZ-isolated egress."
  type        = bool
  default     = true
}

variable "cluster_version" {
  description = "Kubernetes version supported by EKS in the selected region."
  type        = string

  validation {
    condition     = can(regex("^1\\.[0-9]+$", var.cluster_version))
    error_message = "cluster_version must use the Kubernetes major.minor form, such as 1.33."
  }
}

variable "cluster_endpoint_public_access_cidrs" {
  description = "IPv4 CIDRs permitted to access the public Kubernetes API endpoint."
  type        = set(string)

  validation {
    condition = (
      length(var.cluster_endpoint_public_access_cidrs) > 0 &&
      alltrue([for cidr in var.cluster_endpoint_public_access_cidrs : can(cidrnetmask(cidr))])
    )
    error_message = "Provide one or more valid IPv4 CIDRs trusted to access the public Kubernetes API endpoint."
  }
}

variable "cluster_admin_principal_arn" {
  description = "IAM user or role ARN granted cluster-wide EKS administrator access."
  type        = string

  validation {
    condition     = can(regex("^arn:[^:]+:iam::[0-9]{12}:(user|role)/.+$", var.cluster_admin_principal_arn))
    error_message = "cluster_admin_principal_arn must be an IAM user or role ARN, not an assumed-role session ARN."
  }
}

variable "node_instance_types" {
  description = "EC2 instance types for the managed node group."
  type        = list(string)
  default     = ["t3.medium"]
}

variable "node_min_size" {
  description = "Minimum managed node group size."
  type        = number
  default     = 2

  validation {
    condition     = var.node_min_size >= 1 && var.node_min_size == floor(var.node_min_size)
    error_message = "node_min_size must be a positive integer."
  }
}

variable "node_desired_size" {
  description = "Desired managed node group size."
  type        = number
  default     = 2

  validation {
    condition = (
      var.node_desired_size >= var.node_min_size &&
      var.node_desired_size <= var.node_max_size &&
      var.node_desired_size == floor(var.node_desired_size)
    )
    error_message = "node_desired_size must be an integer between node_min_size and node_max_size."
  }
}

variable "node_max_size" {
  description = "Maximum managed node group size."
  type        = number
  default     = 4

  validation {
    condition = (
      var.node_max_size >= var.node_min_size &&
      var.node_max_size == floor(var.node_max_size)
    )
    error_message = "node_max_size must be an integer greater than or equal to node_min_size."
  }
}

variable "tags" {
  description = "Tags applied to resources that support tagging."
  type        = map(string)
  default = {
    Project   = "Prism"
    ManagedBy = "Terraform"
  }
}
