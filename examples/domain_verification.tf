resource "authzero_domain_verification" "own" {
  application = "production"
  domain      = authzero_domain.own.domain
}
