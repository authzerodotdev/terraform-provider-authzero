resource "authzero_audit_log" "main" {
  application    = "production"
  retention_days = 730
}
