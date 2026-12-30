<a href="https://authzero.dev"><picture><source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/authzerodotdev/authzerodotdev/main/logo-light.png"><img src="https://raw.githubusercontent.com/authzerodotdev/authzerodotdev/main/logo-dark.png" alt="AuthZero" width="228"></picture></a>

# Terraform provider for AuthZero

Describe the applications, APIs, permissions, roles, organizations, single sign-on connections, own domains, security settings, Vault secrets, Relay routes and Clearance rules of an [AuthZero](https://authzero.dev) tenant in files. It works with Terraform and OpenTofu, version 1.11 or later.

- Start with the [guide](https://developers.authzero.dev/terraform).
- Every resource has a page in [docs](docs/index.md).
- The module [`authzerodotdev/saas/authzero`](https://github.com/authzerodotdev/terraform-authzero-saas) sets up the sign-in of a product with business customers in one step.

```hcl
terraform {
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

resource "authzero_application" "website" {
  tenant                     = "production"
  name                       = "Website"
  redirect_uris              = ["https://app.example.com/callback"]
  token_endpoint_auth_method = "none"
}
```

To build it yourself you need Go: `go build .`

Questions and security reports: [isroil@authzero.dev](mailto:isroil@authzero.dev). The license is [Apache 2.0](LICENSE).
