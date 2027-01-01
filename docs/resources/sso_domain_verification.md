---
page_title: "authzero_sso_domain_verification"
description: >-
  The proof that an email domain belongs to the company of a single sign-on connection.
---

# authzero_sso_domain_verification

The proof that an email domain belongs to the company of a single sign-on connection. AuthZero looks for the TXT record once in each `apply`, and never waits for it. Removing this resource changes nothing in AuthZero. A development application does not need it.

## Example

```hcl
resource "authzero_sso_domain_verification" "northwind" {
  for_each      = authzero_sso_connection.northwind.domain_records
  application   = "production"
  connection_id = authzero_sso_connection.northwind.id
  domain        = each.key
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `connection_id` (text) The ID of the connection, best as a reference to `authzero_sso_connection`.
- `domain` (text) One of the domains of the connection. Let this resource depend on its TXT record.

## Import

Not needed. A domain that is proven already is accepted.
