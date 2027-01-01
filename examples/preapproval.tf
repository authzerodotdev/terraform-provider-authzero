resource "authzero_preapproval" "website" {
  application = "production"
  client_id   = authzero_client.website.client_id
  api         = authzero_api.orders.identifier
  scopes      = ["orders:read"]
}
