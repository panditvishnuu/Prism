output "bucket_name" {
  description = "S3 bucket name to pass to the main infrastructure S3 backend."
  value       = aws_s3_bucket.terraform_state.id
}
