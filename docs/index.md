---
page_title: "AuthZero provider"
description: Describe the applications, APIs, roles, customers, domains and agent access of an AuthZero tenant in files.
---

# AuthZero provider

Describe the applications, APIs, permissions, roles, organizations, single sign-on connections, own domains, security settings, Vault secrets, Relay routes and Clearance rules of a tenant in files. It works with Terraform and OpenTofu, version 1.11 or later.

The [guide](https://developers.authzero.dev/terraform) starts from nothing, and the module [`authzerodotdev/saas/authzero`](https://registry.terraform.io/modules/authzerodotdev/saas/authzero/latest) sets up the sign-in of a product with business customers in one step.

## Example

```hcl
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
```

## Sign in

The provider signs in as a [service client](https://developers.authzero.dev/management-api#service) of your account, with a key and never with a secret. Create a key and register its public part:

```bash
openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out deployment.pem
```

Give the client the role `tenant_admin` for one tenant, or `tenant_owner` to manage an own domain. In a pipeline, set `AUTHZERO_CLIENT_ID` and `AUTHZERO_PRIVATE_KEY`, the content of the key file, and leave out both settings.

No secret is stored in the state. Users, sessions and invitations are not resources, because they change every day and contain personal details.

## Settings

- `ca_certificate_file` (text, optional) The path of a PEM file with your own certificate authority, for an installation that uses one.
- `client_id` (text, optional) The ID of the service client. `AUTHZERO_CLIENT_ID` works too.
- `private_key_file` (text, optional) The path of the private key of the service client, as PEM or as a JWK. Without it, the key itself is read from the environment variable `AUTHZERO_PRIVATE_KEY`.
- `url` (text, optional) The address of the console. `AUTHZERO_URL` works too. The default is `https://console.authzero.dev`.
