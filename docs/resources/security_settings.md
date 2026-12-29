---
page_title: "authzero_security_settings"
description: >-
  The security settings of a tenant.
---

# authzero_security_settings

The security settings of a tenant. They always exist, so there is one resource for each tenant. It manages only the settings that the file names. The others stay as they are in the console, and destroying the resource changes nothing.

## Example

```hcl
resource "authzero_security_settings" "main" {
  tenant      = "production"
  attack_mode = "block"
  dlp         = { payment_card = "block" }
}
```

## Required

- `tenant` (text) The name of the tenant, the first part of its built-in address.

## Optional

- `attack_mode` (text) What happens to requests that look like an attack: `off`, `observe` or `block`.
- `bot_protection` (text) What happens when a program fills in a form that sends an email: `off`, `observe` or `block`. A sign-in page of your own has to send the check before you choose `block`.
- `dlp` (object) Data protection: what happens to each kind of sensitive data. Only the kinds that you name are managed. See [below](#dlp).
- `read_images` (true or false) Whether images may be checked for sensitive data. A model reads them, and it may belong to an outside AI service that then receives them.
- `second_detector` (text) Whether a second detector also judges requests: `off` or `observe`. It never blocks one.
- `web_origins` (set of text) The sites whose pages may report browser signals by themselves, such as `https://app.example.com`. An empty list refuses every page.

<a id="dlp"></a>

## `dlp`

### Optional

- `api_key` (text) What happens to API keys: `allow`, `redact` or `block`.
- `email` (text) What happens to email addresses: `allow`, `redact` or `block`.
- `iban` (text) What happens to numbers of bank accounts: `allow`, `redact` or `block`.
- `jwt` (text) What happens to signed tokens: `allow`, `redact` or `block`.
- `payment_card` (text) What happens to numbers of payment cards: `allow`, `redact` or `block`.
- `person_name` (text) What happens to names of people: `allow`, `redact` or `block`. A model looks for them, and it may belong to an outside AI service that then receives your texts. With `allow` it receives nothing.
- `phone` (text) What happens to phone numbers: `allow`, `redact` or `block`.
- `postal_address` (text) What happens to postal addresses: `allow`, `redact` or `block`. A model looks for them, and it may belong to an outside AI service that then receives your texts. With `allow` it receives nothing.
- `private_key` (text) What happens to private keys: `allow`, `redact` or `block`.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_security_settings.NAME TENANT
```
