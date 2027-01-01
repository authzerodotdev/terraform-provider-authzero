resource "authzero_vault_collection" "services" {
  application = "production"
  name        = "services"
  description = "Keys of the services that our agents call"
}
