---
page_title: "authzero_domain_verification"
description: >-
  The proof that a domain of the tenant is yours.
---

# authzero_domain_verification

The proof that a domain of the tenant is yours. AuthZero looks for the TXT record once in each `apply`, and never waits for it. Removing this resource changes nothing in AuthZero.

## Example

```hcl
resource "authzero_domain_verification" "own" {
  tenant = "production"
  domain = authzero_domain.own.domain
}
```

## Required

- `domain` (text) The domain, best as a reference to `authzero_domain`. Let this resource depend on the TXT record.
- `tenant` (text) The name of the tenant, the first part of its built-in address.

## Import

Not needed. A domain that is proven already is accepted.
