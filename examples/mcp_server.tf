resource "authzero_mcp_server" "tracker" {
  application  = "production"
  key          = "tracker"
  name         = "Issue tracker"
  instructions = "Look up an issue before you change it."
  routes = {
    (authzero_api_description.tracker.route) = ["read"]
  }
}
