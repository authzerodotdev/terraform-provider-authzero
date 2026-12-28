---
page_title: "authzero_vault_collection"
description: >-
  A collection of secrets in the Vault.
---

# authzero_vault_collection

A collection of secrets in the Vault. A service gets access to a whole collection. A collection is deleted only when it is empty.

## Example

```hcl
resource "authzero_vault_collection" "services" {
  tenant      = "production"
  name        = "services"
  description = "Keys of the services that our agents call"
}
```

## Required

- `name` (text) The name of the collection, such as `services`: lowercase letters, digits and hyphens. A change replaces the collection.
- `tenant` (text) The name of the tenant, the first part of its built-in address.

## Optional

- `description` (text) What the secrets are for.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_vault_collection.NAME TENANT/NAME
```
