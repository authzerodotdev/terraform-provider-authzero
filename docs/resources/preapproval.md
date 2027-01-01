---
page_title: "authzero_preapproval"
description: >-
  A client that you approve in advance, so that people are not asked.
---

# authzero_preapproval

A client that you approve in advance, so that people are not asked. It gives nobody a permission. It lasts as long as it is in the file: removing it ends the access that rests on it at once.

## Example

```hcl
resource "authzero_preapproval" "website" {
  application = "production"
  client_id   = authzero_client.website.client_id
  api         = authzero_api.orders.identifier
  scopes      = ["orders:read"]
}
```

## Required

- `api` (text) The identifier of the API, such as `https://api.example.com`, or the UserInfo address of the application to share the name and email of a person. A change replaces the approval.
- `application` (text) The name of the application, the first part of its built-in address.
- `client_id` (text) The client ID of a client that signs people in. A change replaces the approval.
- `scopes` (set of text) What the client may ask for without a question, at least one scope.

## Optional

- `tenant_id` (text) Only when a person acts for this tenant. Without it, for everybody. A change replaces the approval.

## Outputs

- `ends_at` (text) Always empty after `apply`. When somebody gives the approval an end in the console, the plan shows it, and `apply` takes the end away.
- `id` (text) The ID that AuthZero chose.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_preapproval.NAME APPLICATION/ID
```
