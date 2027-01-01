resource "authzero_clearance_client_rules" "main" {
  application = "production"
  rules = [
    {
      name          = "Refunds"
      resource_type = "refund"
      actions       = ["create"]
      approval      = { tenant_id = authzero_tenant.northwind.id, role = authzero_role.viewer.name }
    },
  ]
}
