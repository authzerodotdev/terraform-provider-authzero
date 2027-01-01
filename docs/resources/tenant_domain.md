---
page_title: "authzero_tenant_domain"
description: >-
  An email domain of a tenant.
---

# authzero_tenant_domain

An email domain of a tenant. By itself it changes nothing for anybody. The tenant publishes the TXT record from the outputs, `authzero_tenant_domain_verification` proves it, and `authzero_tenant_domain_policy` says what it does.

## Example

```hcl
resource "authzero_tenant_domain" "customer" {
  application = "production"
  tenant_id   = authzero_tenant.northwind.id
  domain      = "example.com"
}

output "record_for_the_customer" {
  value = {
    name  = authzero_tenant_domain.customer.record_name
    value = authzero_tenant_domain.customer.record_value
  }
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `domain` (text) The domain of the email addresses, such as `example.com`. Services where anybody can get an address are refused. A change replaces the domain. People stay members.
- `tenant_id` (text) The ID of the tenant, best as a reference to `authzero_tenant`.

## Outputs

- `record_name` (text) The name of the TXT record that proves the domain.
- `record_value` (text) The value of that TXT record.
- `state` (text) `pending_verification`, `verified`, or `lapsed` after the TXT record was missing for a week. A lapsed domain does nothing until the record is back.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_tenant_domain.NAME APPLICATION/TENANT_ID/DOMAIN
```
