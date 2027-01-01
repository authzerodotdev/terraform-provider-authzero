resource "authzero_sso_domain_verification" "northwind" {
  for_each      = authzero_sso_connection.northwind.domain_records
  application   = "production"
  connection_id = authzero_sso_connection.northwind.id
  domain        = each.key
}
