terraform {
  required_version = ">= 1.11"

  required_providers {
    authzero = {
      source = "authzerodotdev/authzero"
    }
  }
}

provider "authzero" {
  client_id        = "deployment"
  private_key_file = "deployment.pem"
}
