---
page_title: "authzero_vault_secret"
description: >-
  A secret in the Vault that belongs to the tenant or to an organization.
---

# authzero_vault_secret

A secret in the Vault that belongs to the tenant or to an organization. Secrets of people are not in a file. Terraform does not read the value back: if somebody replaces it in the console, the new value stays until `value_version` changes.

## Example

```hcl
variable "tracker_key" {
  type      = string
  default   = null
  sensitive = true
  ephemeral = true
}

resource "authzero_vault_secret" "tracker" {
  tenant        = "production"
  collection    = authzero_vault_collection.services.name
  name          = "tracker"
  value         = var.tracker_key
  value_version = "1"
  relay         = { server = "https://api.example.com" }
}
```

## Required

- `collection` (text) The name of the collection. A change replaces the secret.
- `name` (text) The name of the secret, such as `github-token`: lowercase letters, digits, hyphens, dots and underscores. Names are not encrypted. A change replaces the secret.
- `tenant` (text) The name of the tenant, the first part of its built-in address.
- `value_version` (text) Any text, such as `1`. Change it to send a new `value`, because Terraform cannot see that the value itself changed.

## Optional

- `expires_at` (text) When the value stops working, in UTC, such as `2027-01-31T00:00:00Z`. Services do not get it after that.
- `organization_id` (text) The ID of the organization that the secret belongs to. Without it, the secret belongs to the tenant. A change replaces the secret.
- `relay` (object) Makes the secret for Relay only. No service can read it then, and Relay sends it to one server. Taking `relay` away replaces the secret. See [below](#relay).
- `value` (text, never stored) The secret itself. Terraform does not store it, so it needs Terraform 1.11 or OpenTofu 1.11, or a later one. It is needed when the secret is created and whenever something about it changes, because AuthZero saves them together.

<a id="relay"></a>

## `relay`

### Required

- `server` (text) The only server that gets the secret, such as `https://api.github.com`, without a path.

### Optional

- `attach` (text) How the secret is sent: `bearer` as a bearer token, `header` in a header of your choice, or `basic` as a password. The default is `bearer`.
- `header` (text) The name of the header, such as `X-Api-Key`. Only with `header`.
- `prefix` (text) A word before the secret, such as `Token`. Only with `header`.
- `username` (text) The user name. Only with `basic`.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_vault_secret.NAME TENANT/COLLECTION/NAME
terraform import authzero_vault_secret.NAME TENANT/COLLECTION/NAME/ORGANIZATION_ID
```
