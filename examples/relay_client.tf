resource "authzero_relay_client" "assistant" {
  tenant      = "production"
  route       = authzero_relay_route.tracker.id
  client_id   = authzero_application.website.client_id
  permissions = ["read", "write"]
  depends_on  = [authzero_clearance_rules.tracker]
}
