resource "authzero_security_settings" "main" {
  tenant      = "production"
  attack_mode = "block"
  dlp         = { payment_card = "block" }
}
