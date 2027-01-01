---
page_title: "authzero_api_description"
description: >-
  What the API behind a route of Relay can do: exactly one of `document`, `descriptors` and `graphql`, as the route `speaks`.
---

# authzero_api_description

What the API behind a route of Relay can do: exactly one of `document`, `descriptors` and `graphql`, as the route `speaks`. The tools of MCP servers are checked against it. AuthZero does not give it back: when somebody replaced it in the console, or after an import, the next plan sends the one from your files again.

## Example

```hcl
resource "authzero_api_description" "tracker" {
  application = "production"
  route       = authzero_relay_route.tracker.id
  document    = file("${path.module}/tracker.yaml")
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `route` (text) The route: use the `id` of `authzero_relay_route`. A change takes the description away from the old route.

## Optional

- `descriptors` (text) For a route that speaks `grpc`: a `FileDescriptorSet` in Base64, at most 2 MB, such as `filebase64("orders.binpb")`. `buf build -o orders.binpb` writes it, and `protoc --include_imports --descriptor_set_out` too.
- `document` (text) For a route that speaks `http`: OpenAPI 3 as JSON or YAML, at most 2 MB, such as `file("orders.yaml")`. Its servers must include the server of the route.
- `graphql` (object) For a route that speaks `graphql`. Agents fill in the variables of these operations and never send a query of their own. See [below](#graphql).

## Outputs

- `created_at` (text) When AuthZero got the description.
- `title` (text) The title in the description.
- `version` (text) The version in the description.

<a id="graphql"></a>

## `graphql`

### Required

- `operations` (text) Queries and mutations with a name, 1 to 100, and their fragments.
- `schema` (text) The schema language, or the answer to the introspection query as JSON.

### Optional

- `scalars` (map of text) How the scalars of the schema are written in JSON: `string`, `integer`, `number` or `boolean`, such as `{ DateTime = "string" }`. A scalar that is not here has no type.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_api_description.NAME APPLICATION/ROUTE
```
