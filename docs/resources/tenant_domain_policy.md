---
page_title: "authzero_tenant_domain_policy"
description: >-
  What happens to people who prove an email address at a domain of a tenant.
---

# authzero_tenant_domain_policy

What happens to people who prove an email address at a domain of a tenant. The domain must be proven, and only one tenant can have a policy for it. It counts from now on: people who are there already are brought in in the console. After `destroy` nobody new comes in, and everybody stays what they are.

## Example

```hcl
resource "authzero_tenant_domain_policy" "customer" {
  application = "production"
  tenant_id   = authzero_tenant.northwind.id
  domain      = authzero_tenant_domain_verification.customer.domain
  policy      = "join"
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `domain` (text) The domain, best as a reference to `authzero_tenant_domain_verification`, so that it is proven first.
- `policy` (text) `join`: they become members, without a role. `manage`: the tenant also manages their accounts and can suspend them everywhere. `none`: nothing happens.
- `tenant_id` (text) The ID of the tenant, best as a reference to `authzero_tenant`.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_tenant_domain_policy.NAME APPLICATION/TENANT_ID/DOMAIN
```
