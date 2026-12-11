resource "centoculus_maintenance" "db_upgrade" {
  status_page_id = centoculus_status_page.public.id
  title          = "Database upgrade"
  body           = "Checkout may be unavailable for a few minutes."
  starts_at      = "2026-12-20T02:00:00Z"
  ends_at        = "2026-12-20T03:00:00Z"
}
