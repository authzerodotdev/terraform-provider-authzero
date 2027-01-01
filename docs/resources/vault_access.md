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
  application = "production"
  collection  = authzero_vault_collection.services.name
  client_id   = authzero_client.reports.client_id
  read        = true
  write       = false
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `client_id` (text) The client ID of the client. It needs the grant type `client_credentials` and belongs to no tenant. A change takes the access away from the old client.
- `collection` (text) The name of the collection. A change takes the access to the old collection away.
- `read` (true or false) Whether it may list the secrets and read their values. It never reads a secret for Relay.
- `write` (true or false) Whether it may store and delete secrets. This does not include reading.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_vault_access.NAME APPLICATION/COLLECTION/CLIENT_ID
```
