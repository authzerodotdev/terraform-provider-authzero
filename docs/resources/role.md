---
page_title: "authzero_role"
description: >-
  A role of an application: a name for a list of permissions.
---

# authzero_role

A role of an application: a name for a list of permissions. People and services hold it in a tenant. Who holds it is not in the file.

## Example

```hcl
resource "authzero_role" "viewer" {
  application = "production"
  name        = "viewer"
  description = "Sees orders"
  permissions = [authzero_permission.read.name]
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `name` (text) The name of the role, such as `editor`. A change replaces the role, and everybody who holds the old one loses it.

## Optional

- `description` (text) What the role is for.
- `permissions` (set of text) The names of the permissions. A change counts for everybody who holds the role from their next request.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_role.NAME APPLICATION/NAME
```
