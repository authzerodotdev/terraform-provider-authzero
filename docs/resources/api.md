---
page_title: "authzero_api"
description: >-
  An API or an MCP server that accepts access tokens of a tenant.
---

# authzero_api

An API or an MCP server that accepts access tokens of a tenant.

## Example

```hcl
resource "authzero_api" "orders" {
  tenant                 = "production"
  identifier             = "https://orders.example.com"
  name                   = "Orders"
  scopes                 = ["orders:read", "orders:write"]
  entitlement_namespaces = ["orders"]
}
```

## Required

- `identifier` (text) The address of the API, which is the audience of its tokens, such as `https://api.example.com`. It never changes, and after the API is destroyed it cannot be used again in the tenant.
- `name` (text) The name that people see when they allow access.
- `tenant` (text) The name of the tenant, the first part of its built-in address.

## Optional

- `access_token_signing_alg` (text) How AuthZero signs the access tokens for the API: `ES256` or `RS256`. Choose `RS256` for a reader that cannot verify `ES256`. The default is `ES256`.
- `entitlement_namespaces` (set of text) The namespaces whose permissions the access tokens carry.
- `mcp_server` (true or false) Whether the API is an MCP server. The console and the agent map call it that, and nothing else changes. The default is `false`.
- `requires_organization` (true or false) Whether every token for the API must speak for an organization. The default is `false`.
- `scopes` (set of text) The scopes that an application can ask for.

## Outputs

- `id` (text) The ID that AuthZero chose.
- `serving_client_id` (text) The application that checks tokens for the API, if one was linked.
- `state` (text) `active` or `disabled`. APIs are disabled in the console, and Terraform leaves that as it is.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_api.NAME TENANT/ID
```
