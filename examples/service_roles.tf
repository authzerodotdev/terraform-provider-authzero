resource "authzero_client" "sync" {
  application                = "production"
  name                       = "Sync"
  grant_types                = ["client_credentials"]
  token_endpoint_auth_method = "private_key_jwt"
  jwks                       = file("sync.jwks.json")
  tenant_id                  = authzero_tenant.northwind.id
}

resource "authzero_service_roles" "sync" {
  application = "production"
  tenant_id   = authzero_tenant.northwind.id
  client_id   = authzero_client.sync.client_id
  roles       = [authzero_role.viewer.name]
}
