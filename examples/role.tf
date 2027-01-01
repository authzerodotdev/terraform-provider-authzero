resource "authzero_role" "viewer" {
  application = "production"
  name        = "viewer"
  description = "Sees orders"
  permissions = [authzero_permission.read.name]
}
