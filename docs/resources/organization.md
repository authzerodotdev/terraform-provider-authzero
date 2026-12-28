---
page_title: "authzero_organization"
description: >-
  An organization of a tenant, such as a company that uses your product.
---

# authzero_organization

An organization of a tenant, such as a company that uses your product. Its members are people, and they are not in the file.

## Example

```hcl
resource "authzero_organization" "northwind" {
  tenant       = "production"
  name         = "northwind"
  display_name = "Northwind"
}
```

## Required

- `name` (text) The short name, unique in the tenant, with lowercase letters, digits and hyphens. An application can name the organization with it when a person signs in.
- `tenant` (text) The name of the tenant, the first part of its built-in address.

## Optional

- `allowed_resources` (set of text) The identifiers of the APIs that members can get tokens for in the name of the organization. Without it, all APIs. An empty list means none.
- `display_name` (text) The name that people see. Without it they see `name`.

## Outputs

- `id` (text) The ID that AuthZero chose. Tokens carry it as `org_id`.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_organization.NAME TENANT/ID
```
