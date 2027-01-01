---
page_title: "authzero_clearance_client_rules"
description: >-
  When people have to agree before your own applications let an agent do something.
---

# authzero_clearance_client_rules

When people have to agree before your own applications let an agent do something. There is one resource for each application, and it manages all of these rules. Destroying it leaves the rules as they are, so that nothing becomes allowed by accident: to take them away, apply `rules = []` first.

## Example

```hcl
resource "authzero_clearance_client_rules" "main" {
  application = "production"
  rules = [
    {
      name          = "Refunds"
      resource_type = "refund"
      actions       = ["create"]
      approval      = { tenant_id = authzero_tenant.northwind.id, role = authzero_role.viewer.name }
    },
  ]
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.

## Optional

- `rules` (list of object) The rules. An action of a type of resource is in one rule only. The default is no rules. See [below](#rules).

<a id="rules"></a>

## `rules`

### Required

- `approval` (object) Who is asked, and how. See [below](#approval).
- `name` (text) The name of the rule, once in the list.
- `resource_type` (text) The type of the resource that the client asks about, such as `refund`.

### Optional

- `actions` (set of text) The actions that it is about, such as `create`. Without it, the rule is about every action.
- `ask` (text) `always` asks each time, and `engine` only when your authorization engine says so. The default is `always`.

<a id="approval"></a>

## `approval`

### Optional

- `expires_in` (number) The seconds after which the question ends without an answer, from 60 to 86400. The default is 600.
- `passkey` (true or false) Whether they have to confirm with a passkey. The default is `false`.
- `person` (true or false) Whether the person whom the agent works for answers. Give either `person`, or `tenant_id` and `role`.
- `role` (text) The role that the people who answer have in the tenant.
- `tenant_id` (text) The ID of the tenant whose people answer.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_clearance_client_rules.NAME APPLICATION
```
