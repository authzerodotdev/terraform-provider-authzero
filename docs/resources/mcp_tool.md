---
page_title: "authzero_mcp_tool"
description: >-
  A tool of an MCP server.
---

# authzero_mcp_tool

A tool of an MCP server. It is checked against the OpenAPI file of the route, so let it depend on `authzero_api_description`: use its `route` here. Every change is a new version, and agents see it the next time they list the tools.

## Example

```hcl
resource "authzero_mcp_tool" "get_issue" {
  application = "production"
  server      = authzero_mcp_server.tracker.id
  route       = authzero_api_description.tracker.route
  source      = file("${path.module}/get_issue.json")
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `route` (text) The route that the tool calls: use the `route` of `authzero_api_description`.
- `server` (text) The MCP server: use the `id` of `authzero_mcp_server`.
- `source` (text) The tool in the language `authzero.tool/v1`, as JSON, such as `file("get_order.json")` or `jsonencode({…})`. The console and the SDKs draft one for each operation. A change of the `name` in it replaces the tool.

## Optional

- `published` (true or false) Whether agents can use the latest version. With `false`, no agent sees the tool. The default is `true`.

## Outputs

- `name` (text) The name in the source.
- `state` (text) `open` when agents can use it, `draft` when it is not published, and `not_given` when the route does not let the server do everything that the tool needs.
- `version` (number) The latest version.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_mcp_tool.NAME APPLICATION/SERVER/TOOL
```
