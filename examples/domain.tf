resource "authzero_domain" "own" {
  application = "production"
  domain      = "auth.example.com"
}

output "records" {
  value = {
    txt   = { name = authzero_domain.own.record_name, value = authzero_domain.own.record_value }
    cname = { name = authzero_domain.own.domain, value = authzero_domain.own.target }
  }
}
