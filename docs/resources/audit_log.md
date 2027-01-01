---
page_title: "authzero_audit_log"
description: >-
  How long the audit log of an application is kept.
---

# authzero_audit_log

How long the audit log of an application is kept. An application always has the log, so there is one resource for each application, and destroying it changes nothing.

## Example

```hcl
resource "authzero_audit_log" "main" {
  application    = "production"
  retention_days = 730
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `retention_days` (number) How many days a record is kept, from 90 to 3650. An application starts with 400. A shorter time counts after 7 days, and until then the old value takes it back.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_audit_log.NAME APPLICATION
```
