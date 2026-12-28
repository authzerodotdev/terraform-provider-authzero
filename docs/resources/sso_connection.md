---
page_title: "authzero_sso_connection"
description: >-
  A connection through which the people of a company sign in with the provider of that company, with OpenID Connect or SAML.
---

# authzero_sso_connection

A connection through which the people of a company sign in with the provider of that company, with OpenID Connect or SAML. User sync is turned on in the console, because its token is shown only once and Terraform would keep it in its state.

## Example

```hcl
variable "northwind_secret" {
  type      = string
  default   = null
  sensitive = true
  ephemeral = true
}

resource "authzero_sso_connection" "northwind" {
  tenant                = "production"
  name                  = "Northwind"
  issuer                = "https://login.northwind.example"
  client_id             = "authzero"
  client_secret         = var.northwind_secret
  client_secret_version = "1"
  domains               = ["northwind.example"]
  organization_id       = authzero_organization.northwind.id
}
```

## Required

- `name` (text) The name that people see on the sign-in page.
- `tenant` (text) The name of the tenant, the first part of its built-in address.

## Optional

- `accepts_assertions` (true or false) Whether applications get access tokens for people of this provider with an identity assertion that it signed (ID-JAG). OpenID Connect only. The default is `false`.
- `client_id` (text) The client ID that the provider gave out. OpenID Connect only. After a change AuthZero matches people by their address again.
- `client_secret` (text, never stored) The client secret that the provider gave out. OpenID Connect only. Terraform does not store it, so it needs Terraform 1.11 or OpenTofu 1.11, or a later one. It is sent when `client_secret_version`, `issuer` or `client_id` changes.
- `client_secret_version` (text) Any text, such as `1`. Change it to send a new `client_secret`, because Terraform cannot see that the secret itself changed.
- `create_users` (true or false) Whether a person who is new becomes a user at the first sign-in. The default is `true`.
- `domains` (set of text) The email domains of the company, such as `example.com`. A domain belongs to one connection. Each one has to be proven with the record in `domain_records`, except in a development tenant.
- `issuer` (text) The address of the provider. OpenID Connect only, and needed there. With SAML it is an output: the entity ID in the metadata of the provider. After a change AuthZero matches people by their address again.
- `metadata` (text) The metadata of the provider as XML, if it has no address. SAML only.
- `metadata_url` (text) The address of the metadata of the provider. SAML only. AuthZero reads new certificates from there.
- `organization_id` (text) The ID of the organization that people join when they sign in for the first time.
- `protocol` (text) `oidc` for OpenID Connect or `saml` for SAML 2.0. The default is `oidc`. A change replaces the connection.
- `required` (true or false) Whether people with an address in a proven domain can sign in only through this connection. The default is `false`.

## Outputs

- `domain_records` (map of object) For each domain the TXT record that proves it. Its keys are known in the plan, so `for_each` can create the records. See [below](#domain_records).
- `entity_id` (text) The entity ID of AuthZero for the provider, and the address of its metadata. SAML only.
- `id` (text) The ID that AuthZero chose.
- `redirect_uri` (text) Register this address at the provider. SAML calls it assertion consumer service.
- `state` (text) `active`, `incomplete` while a proven domain or something of the provider is missing, or `paused`. Connections are paused in the console, and Terraform leaves that as it is.

<a id="domain_records"></a>

## `domain_records`

### Outputs

- `record_name` (text) The name of the TXT record.
- `record_value` (text) The value of the TXT record.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_sso_connection.NAME TENANT/ID
```
