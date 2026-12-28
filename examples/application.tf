resource "authzero_application" "website" {
  tenant                     = "production"
  name                       = "Website"
  redirect_uris              = ["https://app.example.com/callback"]
  grant_types                = ["authorization_code", "refresh_token"]
  token_endpoint_auth_method = "none"
}

resource "authzero_application" "reports" {
  tenant                     = "production"
  name                       = "Reports"
  grant_types                = ["client_credentials"]
  token_endpoint_auth_method = "private_key_jwt"
  jwks                       = file("reports.jwks.json")
}
