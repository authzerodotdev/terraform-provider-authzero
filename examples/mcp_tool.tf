resource "authzero_mcp_tool" "get_issue" {
  application = "production"
  server      = authzero_mcp_server.tracker.id
  route       = authzero_api_description.tracker.route
  source      = file("${path.module}/get_issue.json")
}
