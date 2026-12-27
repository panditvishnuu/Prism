variable "aws_region" {
  description = "AWS region where the Terraform state bucket is created."
  type        = string
  default     = "ap-south-1"
}

variable "tags" {
  description = "Tags applied to the Terraform state bucket."
  type        = map(string)
  default = {
    Project   = "Prism"
    ManagedBy = "Terraform"
    Purpose   = "TerraformState"
  }
}
