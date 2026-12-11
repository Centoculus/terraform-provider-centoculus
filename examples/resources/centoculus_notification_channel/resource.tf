resource "centoculus_notification_channel" "ops_mail" {
  type   = "email"
  name   = "Ops team"
  config = { email = "ops@example.com" }
}

resource "centoculus_notification_channel" "slack" {
  type        = "slack"
  name        = "Slack #alerts"
  config      = { url = var.slack_webhook_url }
  events      = ["down", "recovered"]
  monitor_ids = [centoculus_monitor.shop.id]
}
