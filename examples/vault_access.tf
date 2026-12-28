resource "authzero_vault_access" "reports" {
  tenant     = "production"
  collection = authzero_vault_collection.services.name
  client_id  = authzero_application.reports.client_id
  read       = true
  write      = false
}
