---
page_title: "authzero_domain_policy"
description: >-
  Who may say what the proven email domain of a tenant does.
---

# authzero_domain_policy

Who may say what the proven email domain of a tenant does. An application always has this setting, so there is one resource for each application, and destroying it changes nothing.

## Example

```hcl
resource "authzero_domain_policy" "main" {
  application = "production"
  decided_by  = "tenants"
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `decided_by` (text) `administrators`: only you. `tenants`: also the administrators of a tenant, with the tenant API. `nobody`: every policy rests and does nothing. An application starts with `administrators`.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_domain_policy.NAME APPLICATION
```
