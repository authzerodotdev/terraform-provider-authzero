resource "authzero_service_access" "reports" {
  application = "production"
  client_id   = authzero_client.reports.client_id
  api         = authzero_api.orders.identifier
  scopes      = ["orders:read"]
}
