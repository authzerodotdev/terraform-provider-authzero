resource "authzero_consent_policy" "main" {
  application = "production"
  agent_days  = 14
  new_clients = "administrators"
}
