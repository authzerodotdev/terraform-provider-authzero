resource "authzero_clearance_rules" "tracker" {
  application = "production"
  route       = authzero_relay_route.tracker.id
  rules = [
    {
      name    = "No deletions"
      methods = ["DELETE"]
      path    = "/**"
      answer  = "refuse"
      mode    = "enforce"
    },
    {
      name     = "New projects"
      methods  = ["POST"]
      path     = "/projects"
      answer   = "ask"
      mode     = "enforce"
      approval = { person = true, show = ["/name"] }
    },
  ]
}
