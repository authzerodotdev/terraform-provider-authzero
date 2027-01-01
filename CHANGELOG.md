# Changelog

## 0.4.0

**The words of AuthZero changed, and this version needs AuthZero 0.4.0.** The old names do not work any more. How to keep your state: https://developers.authzero.dev/self-hosting/upgrade-to-0-4#terraform

| Before | Now |
| --- | --- |
| `authzero_application` | `authzero_client` |
| `authzero_clearance_application_rules` | `authzero_clearance_client_rules` |
| `authzero_organization` | `authzero_tenant` |
| `authzero_tenant_address` | `authzero_application_address` |
| `tenant` in the provider and in every resource | `application` |
| `organization_id` | `tenant_id` |
| `requires_organization` in `authzero_api` | `requires_tenant` |

New resources:

- `authzero_api_description`, `authzero_mcp_server` and `authzero_mcp_tool`: an API becomes an MCP server with tools.
- `authzero_audit_log`: how long the audit log is kept.
- `authzero_consent_policy` and `authzero_preapproval`: who can allow a client something, and which clients are approved in advance.
- `authzero_service_roles`: all the roles that a service holds in its application.
- `authzero_domain_policy`, `authzero_tenant_domain`, `authzero_tenant_domain_verification` and `authzero_tenant_domain_policy`: tenants prove their email domains, and who has an address there becomes a member.

New settings:

- `authzero_api`: `access_token_lifetime_seconds`, `access_token_format`, `scope_descriptions` and `object_types`.
- `authzero_relay_route`: `speaks` for MCP servers, gRPC and GraphQL. `token` for an API of your own, `client` for OAuth client credentials, and `none`. `answer_protection` and `answer_instructions` check what the service answers.
- `authzero_vault_secret`: `attach = "aws_v4"` with `key_id`, `region` and `service`, for services that want signed requests.
- `authzero_security_settings`: data protection reads files.

An error now names every problem of a tool or of an OpenAPI file.

## 0.3.0

- `authzero_relay_route` and `authzero_clearance_rules`: `methods` can have `WEBSOCKET`. `GET` does not include it, and the permissions of a new route do not have it.

## 0.2.0

- `authzero_security_settings`: data protection can find names (`person_name`) and postal addresses (`postal_address`) and read images (`read_images`). An installation offers this only when it is connected to an outside AI service.
- `authzero_relay_route`: `data_protection` says what happens to sensitive data in the requests. The new output `signed` says whether Relay signs the calls.
- `authzero_application`: `token_endpoint_auth_method` can be `workload_identity`, for sandboxes.

## 0.1.0

- The first version: applications, APIs, permissions, roles, organizations, single sign-on connections, own domains, security settings, Vault, Relay and Clearance.
