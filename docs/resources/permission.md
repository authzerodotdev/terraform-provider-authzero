---
page_title: "authzero_permission"
description: >-
  A permission of an application.
---

# authzero_permission

A permission of an application. Roles are made of permissions.

## Example

```hcl
resource "authzero_permission" "read" {
  application = "production"
  name        = "orders:read"
  description = "See orders"
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `name` (text) What is allowed, as `namespace:action`, such as `documents:read`. The namespaces `op` and `authzero` are reserved. A change replaces the permission, and every role loses the old one.

## Optional

- `description` (text) What the permission means, for the people who build roles.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_permission.NAME APPLICATION/NAME
```
