resource "authzero_tenant_domain_policy" "customer" {
  application = "production"
  tenant_id   = authzero_tenant.northwind.id
  domain      = authzero_tenant_domain_verification.customer.domain
  policy      = "join"
}
