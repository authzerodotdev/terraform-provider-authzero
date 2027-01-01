---
page_title: "authzero_mcp_server"
description: >-
  An MCP server that Relay hosts for you.
---

# authzero_mcp_server

An MCP server that Relay hosts for you. Its tools are `authzero_mcp_tool`, and they call your API through routes of Relay. The tools of an MCP server that you have already are not in a file: a person looks at each of them in the console and allows it. People sign in to it with the organizations of the application.

## Example

```hcl
resource "authzero_mcp_server" "tracker" {
  application  = "production"
  key          = "tracker"
  name         = "Issue tracker"
  instructions = "Look up an issue before you change it."
  routes = {
    (authzero_api_description.tracker.route) = ["read"]
  }
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `key` (text) The name of the server in its address, such as `orders`: lowercase letters, digits and hyphens. A change replaces the server.

## Optional

- `domain` (text) A verified domain of the application for the address of the server, such as `mcp.example.com`. Without it, the server is on the address of the application. People sign in again after a change.
- `instructions` (text) Tells the agent what the server is for and how its tools belong together, at most 2,000 characters.
- `name` (text) The name that people see when they connect. Without it, the name is the key.
- `plans` (map of set of text) The operations that agents may use in plans of their own, by route. Only operations that read are possible, at most 100. Without it, there are no plans.
- `routes` (map of set of text) The routes that the tools may use, by the `id` of `authzero_relay_route`, and the names of the permissions there. Routes that somebody added in the console are taken away.

## Outputs

- `id` (text) The same as `key`. Use it in the tools, so that they are made again when the server is replaced.
- `paused` (true or false) Whether the server is paused. Servers are paused in the console, and Terraform leaves that as it is.
- `url` (text) The address for clients.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_mcp_server.NAME APPLICATION/KEY
```
