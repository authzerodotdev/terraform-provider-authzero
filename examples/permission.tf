resource "authzero_permission" "read" {
  tenant      = "production"
  name        = "orders:read"
  description = "See orders"
}
