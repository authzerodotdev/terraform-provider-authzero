---
page_title: "authzero_domain"
description: >-
  A domain of your own for an application.
---

# authzero_domain

A domain of your own for an application. Create the two DNS records from its outputs, prove it with `authzero_domain_verification`, and use it with `authzero_application_address`. The service client needs the role `application_owner`.

## Example

```hcl
resource "authzero_domain" "own" {
  application = "production"
  domain      = "auth.example.com"
}

output "records" {
  value = {
    txt   = { name = authzero_domain.own.record_name, value = authzero_domain.own.record_value }
    cname = { name = authzero_domain.own.domain, value = authzero_domain.own.target }
  }
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `domain` (text) The host name, such as `auth.example.com`. A change replaces the domain.

## Outputs

- `record_name` (text) The name of the TXT record that proves the domain.
- `record_value` (text) The value of that TXT record.
- `state` (text) `pending_verification`, `verified`, or `suspended` after the TXT record was missing for a week.
- `target` (text) Point the domain here with a CNAME record.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_domain.NAME APPLICATION/DOMAIN
```
