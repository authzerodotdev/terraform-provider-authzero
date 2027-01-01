resource "authzero_vault_access" "reports" {
  application = "production"
  collection  = authzero_vault_collection.services.name
  client_id   = authzero_client.reports.client_id
  read        = true
  write       = false
}
