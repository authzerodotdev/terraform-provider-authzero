resource "authzero_security_settings" "main" {
  application = "production"
  attack_mode = "block"
  dlp         = { payment_card = "block" }
}
