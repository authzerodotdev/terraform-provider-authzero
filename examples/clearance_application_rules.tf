resource "authzero_clearance_application_rules" "main" {
  tenant = "production"
  rules = [
    {
      name          = "Refunds"
      resource_type = "refund"
      actions       = ["create"]
      approval      = { organization_id = authzero_organization.northwind.id, role = authzero_role.viewer.name }
    },
  ]
}
