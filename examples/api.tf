resource "authzero_api" "orders" {
  tenant                 = "production"
  identifier             = "https://orders.example.com"
  name                   = "Orders"
  scopes                 = ["orders:read", "orders:write"]
  entitlement_namespaces = ["orders"]
}
