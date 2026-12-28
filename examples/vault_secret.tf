variable "tracker_key" {
  type      = string
  default   = null
  sensitive = true
  ephemeral = true
}

resource "authzero_vault_secret" "tracker" {
  tenant        = "production"
  collection    = authzero_vault_collection.services.name
  name          = "tracker"
  value         = var.tracker_key
  value_version = "1"
  relay         = { server = "https://api.example.com" }
}
