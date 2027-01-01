---
page_title: "authzero_tenant_domain_verification"
description: >-
  The proof that an email domain belongs to a tenant.
---

# authzero_tenant_domain_verification

The proof that an email domain belongs to a tenant. AuthZero looks for the TXT record once in each `apply`, and never waits for it. Removing this resource changes nothing in AuthZero. A development application does not need it.

## Example

```hcl
resource "authzero_tenant_domain_verification" "customer" {
  application = "production"
  tenant_id   = authzero_tenant.northwind.id
  domain      = authzero_tenant_domain.customer.domain
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `domain` (text) The domain, best as a reference to `authzero_tenant_domain`. Let this resource depend on the TXT record.
- `tenant_id` (text) The ID of the tenant, best as a reference to `authzero_tenant`.

## Import

Not needed. A domain that is proven already is accepted.
