terraform {
  required_providers {
    centoculus = {
      source  = "centoculus/centoculus"
      version = "~> 0.1"
    }
  }
}

# Token from the environment variable CENTOCULUS_TOKEN.
provider "centoculus" {}

# White-label or own domain:
# provider "centoculus" {
#   base_url = "https://monitor.example.com/api/v1"
# }
