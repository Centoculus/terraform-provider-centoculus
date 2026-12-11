data "centoculus_monitor_types" "all" {}

output "available_types" {
  value = [for t in data.centoculus_monitor_types.all.types : t.type if t.available]
}
