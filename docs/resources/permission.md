---
page_title: "authzero_permission"
description: >-
  A permission of a tenant.
---

# authzero_permission

A permission of a tenant. Roles are made of permissions.

## Example

```hcl
resource "authzero_permission" "read" {
  tenant      = "production"
  name        = "orders:read"
  description = "See orders"
}
```

## Required

- `name` (text) What is allowed, as `namespace:action`, such as `documents:read`. The namespaces `op` and `authzero` are reserved. A change replaces the permission, and every role loses the old one.
- `tenant` (text) The name of the tenant, the first part of its built-in address.

## Optional

- `description` (text) What the permission means, for the people who build roles.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_permission.NAME TENANT/NAME
```
