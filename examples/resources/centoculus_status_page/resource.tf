resource "centoculus_status_page" "public" {
  slug          = "acme"
  title         = "Acme status"
  description   = "Current state of our services."
  custom_domain = "status.acme.com"

  monitors = [
    { id = centoculus_monitor.shop.id, display_name = "Web shop", group = "Customers" },
    { id = centoculus_monitor.api.id, group = "Developers" },
  ]
}
