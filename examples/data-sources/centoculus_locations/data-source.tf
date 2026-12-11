data "centoculus_locations" "all" {}

output "location_codes" {
  value = data.centoculus_locations.all.codes
}
