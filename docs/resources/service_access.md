---
page_title: "authzero_service_access"
description: >-
  The scopes that a service may ask for at one API by itself, without a person.
---

# authzero_service_access

The scopes that a service may ask for at one API by itself, without a person.

## Example

```hcl
resource "authzero_service_access" "reports" {
  application = "production"
  client_id   = authzero_client.reports.client_id
  api         = authzero_api.orders.identifier
  scopes      = ["orders:read"]
}
```

## Required

- `api` (text) The identifier of the API, such as `https://api.example.com`. A change takes the access to the old API away.
- `application` (text) The name of the application, the first part of its built-in address.
- `client_id` (text) The client ID of the client. It needs the grant type `client_credentials`. A change takes the access away from the old client.
- `scopes` (set of text) The scopes, at least one. The API must have them.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_service_access.NAME APPLICATION/CLIENT_ID/API
```
