---
page_title: "authzero_api"
description: >-
  An API or an MCP server that accepts access tokens of an application.
---

# authzero_api

An API or an MCP server that accepts access tokens of an application.

## Example

```hcl
resource "authzero_api" "orders" {
  application            = "production"
  identifier             = "https://orders.example.com"
  name                   = "Orders"
  scopes                 = ["orders:read", "orders:write"]
  entitlement_namespaces = ["orders"]

  scope_descriptions = {
    "orders:read"  = "See your orders"
    "orders:write" = "Place and change orders"
  }
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `identifier` (text) The address of the API, which is the audience of its tokens, such as `https://api.example.com`. It never changes, and after the API is destroyed it cannot be used again in the application.
- `name` (text) The name that people see when they allow access.

## Optional

- `access_token_format` (text) `jwt` or `opaque`. An opaque token says nothing to whoever holds it, and the API asks AuthZero about each one. For that it needs a serving client, which you link in the console. It counts for new tokens. The default is `jwt`.
- `access_token_lifetime_seconds` (number) How long an access token for the API is valid at most, from 60 to 3600 seconds. It counts for new tokens. The default is `3600`.
- `access_token_signing_alg` (text) How AuthZero signs the access tokens for the API: `ES256` or `RS256`. Choose `RS256` for a reader that cannot verify `ES256`. The default is `ES256`.
- `entitlement_namespaces` (set of text) The namespaces whose permissions the access tokens carry.
- `mcp_server` (true or false) Whether the API is an MCP server. The console and the agent map call it that, and nothing else changes. The default is `false`.
- `object_types` (map of text) The kinds of objects that a client can ask for one by one, such as `account`, with their names for people. Add them only when the API checks `authorization_details` in the token.
- `requires_tenant` (true or false) Whether every token for the API must speak for a tenant. The default is `false`.
- `scope_descriptions` (map of text) What a scope allows, in words for the consent page. By the name of the scope.
- `scopes` (set of text) The scopes that a client can ask for.

## Outputs

- `id` (text) The ID that AuthZero chose.
- `serving_client_id` (text) The client that checks tokens for the API, if one was linked.
- `state` (text) `active` or `disabled`. APIs are disabled in the console, and Terraform leaves that as it is.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_api.NAME APPLICATION/ID
```
