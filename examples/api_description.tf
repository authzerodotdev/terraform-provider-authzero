resource "authzero_api_description" "tracker" {
  application = "production"
  route       = authzero_relay_route.tracker.id
  document    = file("${path.module}/tracker.yaml")
}
