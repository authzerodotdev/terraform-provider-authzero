---
page_title: "authzero_tenant"
description: >-
  A tenant of an application, such as a company that uses your product.
---

# authzero_tenant

A tenant of an application, such as a company that uses your product. Its members are people, and they are not in the file.

## Example

```hcl
resource "authzero_tenant" "northwind" {
  application  = "production"
  name         = "northwind"
  display_name = "Northwind"
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `name` (text) The short name, unique in the application, with lowercase letters, digits and hyphens. A client can name the tenant with it when a person signs in.

## Optional

- `allowed_resources` (set of text) The identifiers of the APIs that members can get tokens for in the name of the tenant. Without it, all APIs. An empty list means none.
- `display_name` (text) The name that people see. Without it they see `name`.

## Outputs

- `id` (text) The ID that AuthZero chose. Tokens carry it as `tenant_id`.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_tenant.NAME APPLICATION/ID
```
