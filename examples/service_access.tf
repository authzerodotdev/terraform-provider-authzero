resource "authzero_service_access" "reports" {
  tenant    = "production"
  client_id = authzero_application.reports.client_id
  api       = authzero_api.orders.id
  scopes    = ["orders:read"]
}
