resource "authzero_api" "orders" {
  application            = "production"
  identifier             = "https://orders.example.com"
  name                   = "Orders"
  scopes                 = ["orders:read", "orders:write"]
  entitlement_namespaces = ["orders"]

  scope_descriptions = {
    "orders:read"  = "See your orders"
    "orders:write" = "Place and change orders"
  }
}
