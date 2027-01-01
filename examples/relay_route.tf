resource "authzero_relay_route" "tracker" {
  application = "production"
  key         = "tracker"
  server      = "https://api.example.com"
  secret = {
    collection = authzero_vault_secret.tracker.collection
    name       = authzero_vault_secret.tracker.name
  }
}
