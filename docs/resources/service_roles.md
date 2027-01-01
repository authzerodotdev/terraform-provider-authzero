---
page_title: "authzero_service_roles"
description: >-
  All the roles that a service holds in the tenant it belongs to.
---

# authzero_service_roles

All the roles that a service holds in the tenant it belongs to. Roles that somebody added in the console are taken away by the next `apply`.

## Example

```hcl
resource "authzero_client" "sync" {
  application                = "production"
  name                       = "Sync"
  grant_types                = ["client_credentials"]
  token_endpoint_auth_method = "private_key_jwt"
  jwks                       = file("sync.jwks.json")
  tenant_id                  = authzero_tenant.northwind.id
}

resource "authzero_service_roles" "sync" {
  application = "production"
  tenant_id   = authzero_tenant.northwind.id
  client_id   = authzero_client.sync.client_id
  roles       = [authzero_role.viewer.name]
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `client_id` (text) The client ID of the client. A change takes the roles away from the old client.
- `roles` (set of text) The names of the roles, at least one. An agent holds no role with a permission that changes who has access, such as `authzero:members.manage`.
- `tenant_id` (text) The ID of the tenant. The client has to belong to it: use the same `tenant_id` there.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_service_roles.NAME APPLICATION/TENANT_ID/CLIENT_ID
```
