---
page_title: "authzero_relay_route"
description: >-
  A route of Relay.
---

# authzero_relay_route

A route of Relay. Agents call the service through it, and Relay adds the credential, so that no agent sees it. A route has exactly one of `secret`, `service`, `recipe`, `token`, `client` and `none`.

## Example

```hcl
resource "authzero_relay_route" "tracker" {
  application = "production"
  key         = "tracker"
  server      = "https://api.example.com"
  secret = {
    collection = authzero_vault_secret.tracker.collection
    name       = authzero_vault_secret.tracker.name
  }
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `key` (text) The name of the route in its address, such as `github`: lowercase letters, digits and hyphens. A change replaces the route.
- `server` (text) The address of the service, such as `https://api.github.com`. It may have a path, and Relay adds the path of each call to it. A change replaces the route.

## Optional

- `answer_instructions` (text) What happens to texts in the answers that give orders to the agent: `off` looks for none, `observe` counts them, and `enforce` replaces them with a note. An installation offers this only when it has a decision model, and some installations use an outside AI service for it, which then reads the answers. Without it, a new route has `off`, and Terraform leaves the setting of an existing one as it is.
- `answer_protection` (text) The same for the answers of the service. With `enforce`, Relay reads every answer first: the route streams nothing, opens no WebSocket and passes on only JSON and text of at most 1 MB. Without it, a new route has `off`, and Terraform leaves the setting of an existing one as it is.
- `client` (object) Relay signs in itself with OAuth client credentials and uses the token that it gets. The secret in the Vault has the client ID as its username and the client secret as its value. It is made for Relay, for the server of `token_url`, and attached as `basic`. See [below](#client).
- `data_protection` (text) What happens to sensitive data in the requests: `off` checks nothing, `observe` records what would happen, and `enforce` masks or refuses it. What counts as sensitive is in `dlp` of `authzero_security_settings`. Without it, a new route has `off`, and Terraform leaves the setting of an existing one as it is.
- `name` (text) The name that people see. Without it, the name is the key.
- `none` (true or false) `true` for a server that asks for no credential.
- `permissions` (map of object) What a client can be allowed to do, by name. The default is `read` for `GET` and `HEAD`, and `write` for `POST`, `PUT`, `PATCH` and `DELETE`, on every path. For `grpc` and `graphql`, `read` has `QUERY`, the calls that only read, and `write` has `POST`. A permission that a client has cannot go: take it away from the clients and apply first. See [below](#permissions).
- `recipe` (text) The ID of a published recipe. Relay sends the token that the recipe gets for each call.
- `secret` (object) The secret in the Vault that Relay sends. It has to be made for Relay and for this server. See [below](#secret).
- `service` (text) The key of an outside service. Relay sends the account that the person connected.
- `speaks` (text) What the server speaks: `http`, `mcp` for an MCP server that you have already, `grpc` or `graphql`. Agents use the last three only through an MCP server of AuthZero. For `mcp`, a person looks at each tool in the console and allows it. The default is `http`. A change replaces the route.
- `token` (object) For an API of your own. Relay makes a token of the application for each call, for the person and this API. It is valid for one minute. See [below](#token).

## Outputs

- `base_url` (text) The address that agents call instead of the server.
- `credential` (text) Whether the credential can be used now: `ready`, `missing`, `expired` or `other_server`. It is `each` when every tenant or person has a secret of their own.
- `id` (text) The same as `key`. Use it in the clients and the rules of the route, so that they are made again when the route is replaced.
- `paused` (true or false) Whether the route is paused. Routes are paused in the console, and Terraform leaves that as it is.
- `signed` (true or false) Whether Relay signs each call with the signing key of the agent (Web Bot Auth). This is set in the console, and Terraform leaves it as it is.

<a id="client"></a>

## `client`

### Required

- `collection` (text) The name of the collection.
- `name` (text) The name of the secret.
- `token_url` (text) The token endpoint of the authorization server.

### Optional

- `resource` (text) The audience of the token (RFC 8707). For an MCP server it is the address of the server.
- `scopes` (set of text) What Relay asks for.

<a id="permissions"></a>

## `permissions`

### Required

- `description` (text) What it allows, for the people who read it.

### Optional

- `rules` (list of object) The calls that it allows. One of them has to fit. Required, except for a route that speaks `mcp`: there a permission holds the tools that a person allows with it. See [below](#rules).

<a id="rules"></a>

## `rules`

### Required

- `methods` (set of text) The methods, such as `GET`. `QUERY` is a call that reads and has a body. `WEBSOCKET` allows a WebSocket, which `GET` does not include.
- `path` (text) The path below the server. `*` stands for one part, and `/**` at the end for everything below.

<a id="secret"></a>

## `secret`

### Required

- `collection` (text) The name of the collection.
- `name` (text) The name of the secret.

### Optional

- `owner` (text) Whose secret it is: the one of the `application`, of the `tenant` that the agent works for, or of the `person`. The default is `application`.

<a id="token"></a>

## `token`

### Required

- `api` (text) The identifier of the API, as in `authzero_api`.
- `scopes` (set of text) What the token may do there. The permissions of the route limit it further.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_relay_route.NAME APPLICATION/KEY
```
