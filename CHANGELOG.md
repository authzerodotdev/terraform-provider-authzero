# Changelog

## 0.3.0

- `authzero_relay_route` and `authzero_clearance_rules`: `methods` can have `WEBSOCKET`. `GET` does not include it, and the permissions of a new route do not have it.

## 0.2.0

- `authzero_security_settings`: data protection can find names (`person_name`) and postal addresses (`postal_address`) and read images (`read_images`). An installation offers this only when it is connected to an outside AI service.
- `authzero_relay_route`: `data_protection` says what happens to sensitive data in the requests. The new output `signed` says whether Relay signs the calls.
- `authzero_application`: `token_endpoint_auth_method` can be `workload_identity`, for sandboxes.

## 0.1.0

- The first version: applications, APIs, permissions, roles, organizations, single sign-on connections, own domains, security settings, Vault, Relay and Clearance.
