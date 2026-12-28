---
page_title: "authzero_clearance_application_rules"
description: >-
  When people have to agree before your own applications let an agent do something.
---

# authzero_clearance_application_rules

When people have to agree before your own applications let an agent do something. There is one resource for each tenant, and it manages all of these rules. Destroying it leaves the rules as they are, so that nothing becomes allowed by accident: to take them away, apply `rules = []` first.

## Example

```hcl
resource "authzero_clearance_application_rules" "main" {
  tenant = "production"
  rules = [
    {
      name          = "Refunds"
      resource_type = "refund"
      actions       = ["create"]
      approval      = { organization_id = authzero_organization.northwind.id, role = authzero_role.viewer.name }
    },
  ]
}
```

## Required

- `tenant` (text) The name of the tenant, the first part of its built-in address.

## Optional

- `rules` (list of object) The rules. An action of a type of resource is in one rule only. The default is no rules. See [below](#rules).

<a id="rules"></a>

## `rules`

### Required

- `approval` (object) Who is asked, and how. See [below](#approval).
- `name` (text) The name of the rule, once in the list.
- `resource_type` (text) The type of the resource that the application asks about, such as `refund`.

### Optional

- `actions` (set of text) The actions that it is about, such as `create`. Without it, the rule is about every action.
- `ask` (text) `always` asks each time, and `engine` only when your authorization engine says so. The default is `always`.

<a id="approval"></a>

## `approval`

### Optional

- `expires_in` (number) The seconds after which the question ends without an answer, from 60 to 86400. The default is 600.
- `organization_id` (text) The ID of the organization whose people answer.
- `passkey` (true or false) Whether they have to confirm with a passkey. The default is `false`.
- `person` (true or false) Whether the person whom the agent works for answers. Give either `person`, or `organization_id` and `role`.
- `role` (text) The role that the people who answer have in the organization.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_clearance_application_rules.NAME TENANT
```
