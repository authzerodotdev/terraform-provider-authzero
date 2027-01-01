resource "authzero_tenant_domain" "customer" {
  application = "production"
  tenant_id   = authzero_tenant.northwind.id
  domain      = "example.com"
}

output "record_for_the_customer" {
  value = {
    name  = authzero_tenant_domain.customer.record_name
    value = authzero_tenant_domain.customer.record_value
  }
}
