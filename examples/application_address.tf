resource "authzero_application_address" "own" {
  application = "production"
  host        = authzero_domain_verification.own.domain
}
