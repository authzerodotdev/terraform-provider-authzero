---
page_title: "authzero_relay_client"
description: >-
  An agent that may use a route of Relay, and what it may do there.
---

# authzero_relay_client

An agent that may use a route of Relay, and what it may do there. If the route has Clearance rules, let this resource depend on them with `depends_on`, so that the rules are there first. Limits are set in the console, and Terraform leaves them as they are.

## Example

```hcl
resource "authzero_relay_client" "assistant" {
  tenant      = "production"
  route       = authzero_relay_route.tracker.id
  client_id   = authzero_application.website.client_id
  permissions = ["read", "write"]
  depends_on  = [authzero_clearance_rules.tracker]
}
```

## Required

- `client_id` (text) The client ID of the application. A change takes the route away from the old application.
- `permissions` (set of text) The names of the permissions of the route that it has.
- `route` (text) The route: use the `id` of `authzero_relay_route`. A change takes the old route away from the agent.
- `tenant` (text) The name of the tenant, the first part of its built-in address.

## Optional

- `without_person` (true or false) Whether it may also call the service by itself, when no person is there. It needs its own key for that: the grant type `client_credentials` and `private_key_jwt`. The default is `false`.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_relay_client.NAME TENANT/ROUTE/CLIENT_ID
```
