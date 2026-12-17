# Terraform provider for Centoculus

Manage [Centoculus](https://centoculus.com) monitoring as code: monitors, status pages,
notification channels and maintenance notices.

```terraform
terraform {
  required_providers {
    centoculus = {
      source  = "centoculus/centoculus"
      version = "~> 0.1"
    }
  }
}

provider "centoculus" {} # token from CENTOCULUS_TOKEN

resource "centoculus_monitor" "shop" {
  name   = "Shop"
  type   = "http"
  target = "https://shop.example.com"
}

resource "centoculus_notification_channel" "ops" {
  type   = "email"
  name   = "Ops"
  config = { email = "ops@example.com" }
}

resource "centoculus_status_page" "public" {
  slug     = "acme"
  title    = "Acme status"
  monitors = [{ id = centoculus_monitor.shop.id, display_name = "Web shop" }]
}

resource "centoculus_maintenance" "db" {
  status_page_id = centoculus_status_page.public.id
  title          = "Database upgrade"
  starts_at      = "2026-12-20T02:00:00Z"
  ends_at        = "2026-12-20T03:00:00Z"
}
```

| Resource | Data source |
| --- | --- |
| `centoculus_monitor` | `centoculus_locations` |
| `centoculus_status_page` | `centoculus_monitor_types` |
| `centoculus_notification_channel` | |
| `centoculus_maintenance` (status page notice) | |

All resources can be imported (`terraform import`); see `docs/` for every attribute.

## Authentication

Create an API token in the app under **My account → API tokens** with the scopes the resources
need (`monitors:write`, `status-pages:write`, `notifications:write`; `monitors:read` for the data
sources). Pass it as `token` or the environment variable `CENTOCULUS_TOKEN`. White-label and own
domains set `base_url` (or `CENTOCULUS_BASE_URL`), e.g. `https://monitor.example.com/api/v1`.

## Development

Requires Go (see `go.mod`) and, for acceptance tests, Terraform (downloaded automatically when
missing).

```sh
make build       # compile
make testacc     # acceptance tests against an in-memory stand-in API, no account needed
make generate    # regenerate docs/ from the schema and examples/
```

Local use without the registry: `go install`, then point `~/.terraformrc` at it:

```hcl
provider_installation {
  dev_overrides { "centoculus/centoculus" = "/home/you/go/bin" }
  direct {}
}
```

## Releases

A tag `v0.1.0` runs `.github/workflows/release.yml`: goreleaser builds the zips for every
platform, signs `SHA256SUMS` with the GPG key from the secrets `GPG_PRIVATE_KEY` / `PASSPHRASE`
and creates the GitHub release the Terraform Registry publishes from.

## License

MIT
