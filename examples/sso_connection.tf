variable "northwind_secret" {
  type      = string
  default   = null
  sensitive = true
  ephemeral = true
}

resource "authzero_sso_connection" "northwind" {
  tenant                = "production"
  name                  = "Northwind"
  issuer                = "https://login.northwind.example"
  client_id             = "authzero"
  client_secret         = var.northwind_secret
  client_secret_version = "1"
  domains               = ["northwind.example"]
  organization_id       = authzero_organization.northwind.id
}
