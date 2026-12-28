resource "authzero_tenant_address" "own" {
  tenant = "production"
  host   = authzero_domain_verification.own.domain
}
