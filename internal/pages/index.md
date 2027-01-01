---
page_title: "AuthZero provider"
description: Describe the clients, APIs, roles, customers, domains and agent access of an AuthZero application in files.
---

# AuthZero provider

Describe the clients, APIs, permissions, roles, tenants, single sign-on connections, own domains, security settings, Vault secrets, Relay routes and Clearance rules of an application in files. It works with Terraform and OpenTofu, version 1.11 or later.

The [guide](https://developers.authzero.dev/terraform) starts from nothing, and the module [`authzerodotdev/saas/authzero`](https://registry.terraform.io/modules/authzerodotdev/saas/authzero/latest) sets up the sign-in of a product with business customers in one step.

## Example

```hcl
{{example}}```

## Sign in

The provider signs in as a [service client](https://developers.authzero.dev/management-api#service) of your organization, with a key and never with a secret. Create a key and register its public part:

```bash
openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out deployment.pem
```

Give the client the role `application_admin` for one application, or `application_owner` to manage an own domain. In a pipeline, set `AUTHZERO_CLIENT_ID` and `AUTHZERO_PRIVATE_KEY`, the content of the key file, and leave out both settings.

No secret is stored in the state. Users, sessions and invitations are not resources, because they change every day and contain personal details.

{{settings}}
