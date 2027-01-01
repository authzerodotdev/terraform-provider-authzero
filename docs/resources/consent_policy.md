---
page_title: "authzero_consent_policy"
description: >-
  How long consent lasts, and who lets in a new client.
---

# authzero_consent_policy

How long consent lasts, and who lets in a new client. An application always has this policy, so there is one resource for each application. It manages only the settings that the file names, and destroying it changes nothing.

## Example

```hcl
resource "authzero_consent_policy" "main" {
  application = "production"
  agent_days  = 14
  new_clients = "administrators"
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.

## Optional

- `agent_days` (number) The longest time that a person can allow an agent something for, from 1 to 365 days. It counts for consent from now on. An application starts with 30.
- `new_clients` (text) `people`: a person can allow any client. `administrators`: only what is approved with `authzero_preapproval` or in the console works, and what a person allowed before.
- `unused_days` (number) Consent that no client used for so many days ends, from 1 to 365. It counts at once, also for consent from before. An application starts with 90.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_consent_policy.NAME APPLICATION
```
