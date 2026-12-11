data "centoculus_locations" "all" {}

resource "centoculus_monitor" "shop" {
  name             = "Shop"
  type             = "http"
  target           = "https://shop.example.com"
  interval_seconds = 60
  locations        = data.centoculus_locations.all.codes
}

resource "centoculus_monitor" "shop_keyword" {
  name         = "Shop checkout text"
  type         = "keyword"
  target       = "https://shop.example.com/checkout"
  options_json = jsonencode({ keyword = "Pay now" })
}

resource "centoculus_monitor" "backup" {
  name = "Nightly backup"
  type = "heartbeat"
}

output "backup_ping_url" {
  value = centoculus_monitor.backup.target
}
