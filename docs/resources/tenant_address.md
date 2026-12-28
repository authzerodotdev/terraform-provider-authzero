---
page_title: "authzero_tenant_address"
description: >-
  The address where people of a tenant sign in, and the issuer of its tokens.
---

# authzero_tenant_address

The address where people of a tenant sign in, and the issuer of its tokens. A tenant always has one, so destroying the resource changes nothing. The service client needs the role `tenant_owner`.

## Example

```hcl
resource "authzero_tenant_address" "own" {
  tenant = "production"
  host   = authzero_domain_verification.own.domain
}
```

## Required

- `host` (text) A proven domain of the tenant, best as a reference to `authzero_domain_verification`, or its first address. After a change the old address works for 30 days. Passkeys and the redirect addresses of single sign-on connections have to be set up again.
- `tenant` (text) The name of the tenant, the first part of its built-in address.

## Outputs

- `issuer` (text) The issuer in the tokens of the tenant.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_tenant_address.NAME TENANT
```
