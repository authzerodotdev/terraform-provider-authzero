---
page_title: "authzero_application"
description: >-
  An application of a tenant: a website, a mobile app or a service.
---

# authzero_application

An application of a tenant: a website, a mobile app or a service. AuthZero chooses its client ID and never gives the same one again.

## Example

```hcl
resource "authzero_application" "website" {
  tenant                     = "production"
  name                       = "Website"
  redirect_uris              = ["https://app.example.com/callback"]
  grant_types                = ["authorization_code", "refresh_token"]
  token_endpoint_auth_method = "none"
}

resource "authzero_application" "reports" {
  tenant                     = "production"
  name                       = "Reports"
  grant_types                = ["client_credentials"]
  token_endpoint_auth_method = "private_key_jwt"
  jwks                       = file("reports.jwks.json")
}
```

## Required

- `name` (text) The name that people see when they sign in.
- `tenant` (text) The name of the tenant, the first part of its built-in address.
- `token_endpoint_auth_method` (text) How the application proves who it is: `none` for an application on a person's device, which uses PKCE, `private_key_jwt` for a server, `workload_identity` for a sandbox, which holds no secret and whose platform is set in the console, or `self_signed_tls_client_auth` for an Envoy. An application with a secret can only be imported, because Terraform would keep the secret in its state. A change replaces the application.

## Optional

- `grant_types` (set of text) What the application may do to get tokens. The default is `["authorization_code"]`. A change replaces the application, and it gets a new client ID.
- `id_token_signed_response_alg` (text) How AuthZero signs the ID tokens of the application: `ES256` or `RS256`. Choose `RS256` for a reader that cannot verify `ES256`. The default is `ES256`.
- `jwks` (text) The public keys of the application, as a JWK Set in JSON. Every key needs a `kid`.
- `organization_id` (text) The organization that a service belongs to. A change replaces the application.
- `redirect_uris` (set of text) The addresses that people come back to after signing in. They are needed for the grant type `authorization_code`.
- `require_pkce` (true or false) Whether the application must use PKCE. Leave it on. Only an application with a secret or a key can turn it off.

## Outputs

- `client_id` (text) The client ID that AuthZero chose.
- `state` (text) `active` or `blocked`. Applications are blocked in the console, and Terraform leaves that as it is.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_application.NAME TENANT/CLIENT_ID
```
