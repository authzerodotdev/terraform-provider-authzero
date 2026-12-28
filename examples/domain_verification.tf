resource "authzero_domain_verification" "own" {
  tenant = "production"
  domain = authzero_domain.own.domain
}
