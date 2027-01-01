resource "authzero_permission" "read" {
  application = "production"
  name        = "orders:read"
  description = "See orders"
}
