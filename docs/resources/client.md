---
page_title: "authzero_client"
description: >-
  A client of an application: a website, a mobile app or a service.
---

# authzero_client

A client of an application: a website, a mobile app or a service. AuthZero chooses its client ID and never gives the same one again.

## Example

```hcl
resource "authzero_client" "website" {
  application                = "production"
  name                       = "Website"
  redirect_uris              = ["https://app.example.com/callback"]
  grant_types                = ["authorization_code", "refresh_token"]
  token_endpoint_auth_method = "none"
}

resource "authzero_client" "reports" {
  application                = "production"
  name                       = "Reports"
  grant_types                = ["client_credentials"]
  token_endpoint_auth_method = "private_key_jwt"
  jwks                       = file("reports.jwks.json")
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `name` (text) The name that people see when they sign in.
- `token_endpoint_auth_method` (text) How the client proves who it is: `none` for a client on a person's device, which uses PKCE, `private_key_jwt` for a server, `workload_identity` for a sandbox, which holds no secret and whose platform is set in the console, or `self_signed_tls_client_auth` for an Envoy. A client with a secret can only be imported, because Terraform would keep the secret in its state. A change replaces the client.

## Optional

- `grant_types` (set of text) What the client may do to get tokens. The default is `["authorization_code"]`. A change replaces the client, and it gets a new client ID.
- `id_token_signed_response_alg` (text) How AuthZero signs the ID tokens of the client: `ES256` or `RS256`. Choose `RS256` for a reader that cannot verify `ES256`. The default is `ES256`.
- `jwks` (text) The public keys of the client, as a JWK Set in JSON. Every key needs a `kid`.
- `redirect_uris` (set of text) The addresses that people come back to after signing in. They are needed for the grant type `authorization_code`.
- `require_pkce` (true or false) Whether the client must use PKCE. Leave it on. Only a client with a secret or a key can turn it off.
- `tenant_id` (text) The tenant that a service belongs to. A change replaces the client.

## Outputs

- `client_id` (text) The client ID that AuthZero chose.
- `state` (text) `active` or `blocked`. Clients are blocked in the console, and Terraform leaves that as it is.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_client.NAME APPLICATION/CLIENT_ID
```
