---
page_title: "authzero_relay_route"
description: >-
  A route of Relay.
---

# authzero_relay_route

A route of Relay. Agents call the service through it, and Relay adds the credential, so that no agent sees it. A route has exactly one of `secret`, `service` and `recipe`.

## Example

```hcl
resource "authzero_relay_route" "tracker" {
  tenant = "production"
  key    = "tracker"
  server = "https://api.example.com"
  secret = {
    collection = authzero_vault_secret.tracker.collection
    name       = authzero_vault_secret.tracker.name
  }
}
```

## Required

- `key` (text) The name of the route in its address, such as `github`: lowercase letters, digits and hyphens. A change replaces the route.
- `server` (text) The address of the service, such as `https://api.github.com`. It may have a path, and Relay adds the path of each call to it. A change replaces the route.
- `tenant` (text) The name of the tenant, the first part of its built-in address.

## Optional

- `data_protection` (text) What happens to sensitive data in the requests: `off` checks nothing, `observe` records what would happen, and `enforce` masks or refuses it. What counts as sensitive is in `dlp` of `authzero_security_settings`. Without it, a new route has `off`, and Terraform leaves the setting of an existing one as it is.
- `name` (text) The name that people see. Without it, the name is the key.
- `permissions` (map of object) What a client can be allowed to do, by name. The default is `read` for `GET` and `HEAD`, and `write` for `POST`, `PUT`, `PATCH` and `DELETE`, on every path. A permission that a client has cannot go: take it away from the clients and apply first. See [below](#permissions).
- `recipe` (text) The ID of a published recipe. Relay sends the token that the recipe gets for each call.
- `secret` (object) The secret in the Vault that Relay sends. It has to be made for Relay and for this server. See [below](#secret).
- `service` (text) The key of an outside service. Relay sends the account that the person connected.

## Outputs

- `base_url` (text) The address that agents call instead of the server.
- `credential` (text) Whether the credential can be used now: `ready`, `missing`, `expired` or `other_server`. It is `each` when every organization or person has a secret of their own.
- `id` (text) The same as `key`. Use it in the clients and the rules of the route, so that they are made again when the route is replaced.
- `paused` (true or false) Whether the route is paused. Routes are paused in the console, and Terraform leaves that as it is.
- `signed` (true or false) Whether Relay signs each call with the signing key of the agent (Web Bot Auth). This is set in the console, and Terraform leaves it as it is.

<a id="permissions"></a>

## `permissions`

### Required

- `description` (text) What it allows, for the people who read it.
- `rules` (list of object) The calls that it allows. One of them has to fit. See [below](#rules).

<a id="rules"></a>

## `rules`

### Required

- `methods` (set of text) The methods, such as `GET`. `WEBSOCKET` allows a WebSocket, which `GET` does not include.
- `path` (text) The path below the server. `*` stands for one part, and `/**` at the end for everything below.

<a id="secret"></a>

## `secret`

### Required

- `collection` (text) The name of the collection.
- `name` (text) The name of the secret.

### Optional

- `owner` (text) Whose secret it is: the one of the `tenant`, of the `organization` that the agent works for, or of the `person`. The default is `tenant`.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_relay_route.NAME TENANT/KEY
```
