---
page_title: "authzero_application_address"
description: >-
  The address where people of an application sign in, and the issuer of its tokens.
---

# authzero_application_address

The address where people of an application sign in, and the issuer of its tokens. An application always has one, so destroying the resource changes nothing. The service client needs the role `application_owner`.

## Example

```hcl
resource "authzero_application_address" "own" {
  application = "production"
  host        = authzero_domain_verification.own.domain
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `host` (text) A proven domain of the application, best as a reference to `authzero_domain_verification`, or its first address. After a change the old address works for 30 days. Passkeys and the redirect addresses of single sign-on connections have to be set up again.

## Outputs

- `issuer` (text) The issuer in the tokens of the application.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_application_address.NAME APPLICATION
```
