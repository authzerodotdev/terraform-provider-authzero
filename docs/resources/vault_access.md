---
page_title: "authzero_vault_access"
description: >-
  What a service may do by itself with the secrets of a collection.
---

# authzero_vault_access

What a service may do by itself with the secrets of a collection.

## Example

```hcl
resource "authzero_vault_access" "reports" {
  tenant     = "production"
  collection = authzero_vault_collection.services.name
  client_id  = authzero_application.reports.client_id
  read       = true
  write      = false
}
```

## Required

- `client_id` (text) The client ID of the application. It needs the grant type `client_credentials` and belongs to no organization. A change takes the access away from the old application.
- `collection` (text) The name of the collection. A change takes the access to the old collection away.
- `read` (true or false) Whether it may list the secrets and read their values. It never reads a secret for Relay.
- `tenant` (text) The name of the tenant, the first part of its built-in address.
- `write` (true or false) Whether it may store and delete secrets. This does not include reading.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_vault_access.NAME TENANT/COLLECTION/CLIENT_ID
```
