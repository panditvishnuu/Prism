terraform {
  backend "s3" {
    key          = "prism/terraform.tfstate"
    encrypt      = true
    use_lockfile = true
  }
}
