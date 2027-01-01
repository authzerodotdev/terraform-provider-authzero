---
page_title: "authzero_clearance_rules"
description: >-
  What Clearance checks before a call of a route goes out.
---

# authzero_clearance_rules

What Clearance checks before a call of a route goes out. It manages all the rules of the route. Destroying the resource leaves the rules as they are, so that nothing becomes allowed by accident: to take them away, apply `rules = []` first.

## Example

```hcl
resource "authzero_clearance_rules" "tracker" {
  application = "production"
  route       = authzero_relay_route.tracker.id
  rules = [
    {
      name    = "No deletions"
      methods = ["DELETE"]
      path    = "/**"
      answer  = "refuse"
      mode    = "enforce"
    },
    {
      name     = "New projects"
      methods  = ["POST"]
      path     = "/projects"
      answer   = "ask"
      mode     = "enforce"
      approval = { person = true, show = ["/name"] }
    },
  ]
}
```

## Required

- `application` (text) The name of the application, the first part of its built-in address.
- `route` (text) The route: use the `id` of `authzero_relay_route`.

## Optional

- `rules` (list of object) The rules, in their order. The default is no rules. See [below](#rules).
- `task` (text) Whether an agent has to say what it works on: `none`, `any` for every task, or `server` for a task that your server started. The default is `none`.

<a id="rules"></a>

## `rules`

### Required

- `answer` (text) `refuse` the call, `ask` people, or let the `judge` compare it with the task.
- `methods` (set of text) The methods that it is about, such as `POST`, or `WEBSOCKET` for a WebSocket.
- `name` (text) The name of the rule, once in the list.
- `path` (text) The path that it is about. `*` stands for one part, and `/**` at the end for everything below.

### Optional

- `approval` (object) Who is asked, and how. See [below](#approval).
- `judge` (object) What the judge sees. Only with the answer `judge`, and needed there. See [below](#judge).
- `mode` (text) `observe` only writes down what would happen, and `enforce` does it. The default is `observe`.
- `when` (list of object) What the body of the call has to say. All of them have to fit. Without it, the rule is about every call. See [below](#when).

<a id="approval"></a>

## `approval`

### Optional

- `expires_in` (number) The seconds after which the question ends without an answer, from 60 to 86400. The default is 600.
- `passkey` (true or false) Whether they have to confirm with a passkey. The default is `false`.
- `person` (true or false) Whether the person whom the agent works for answers. Give either `person`, or `tenant_id` and `role`.
- `role` (text) The role that the people who answer have in the tenant.
- `show` (list of text) The fields of the call that the people see, as JSON pointers such as `/amount`.
- `tenant_id` (text) The ID of the tenant whose people answer.

<a id="judge"></a>

## `judge`

### Optional

- `no_answer` (text) What happens when the judge is not sure or does not answer: `refuse`, or `ask` people. The default is `refuse`.
- `show` (list of text) The fields of the call that the judge sees, as JSON pointers such as `/amount`.

<a id="when"></a>

## `when`

### Required

- `field` (text) The field in the body, as a JSON pointer such as `/amount`.

### Optional

- `more_than` (text) A decimal number, as text. It fits when the field is larger.
- `one_of` (list of text) It fits when the field is one of these.

## Import

Something that exists already is never taken over silently. Import it first:

```bash
terraform import authzero_clearance_rules.NAME APPLICATION/ROUTE
```
