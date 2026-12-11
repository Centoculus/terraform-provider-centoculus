package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

var factories = map[string]func() (tfprotov6.ProviderServer, error){
	"centoculus": providerserver.NewProtocol6WithError(New("test")()),
}

func providerBlock(baseURL string) string {
	return fmt.Sprintf(`
provider "centoculus" {
  token    = "test-token"
  base_url = "%s/api/v1"
}
`, baseURL)
}

func TestAccMonitor(t *testing.T) {
	api, server := newFakeAPI(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: providerBlock(server.URL) + `
resource "centoculus_monitor" "shop" {
  name         = "Shop"
  type         = "http"
  target       = "https://shop.example.com"
  locations    = ["eu", "ca"]
  options_json = jsonencode({ keyword = "Welcome" })
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("centoculus_monitor.shop", tfjsonpath.New("status"), knownvalue.StringExact("pending")),
					statecheck.ExpectKnownValue("centoculus_monitor.shop", tfjsonpath.New("interval_seconds"), knownvalue.Int64Exact(60)),
					statecheck.ExpectKnownValue("centoculus_monitor.shop", tfjsonpath.New("paused"), knownvalue.Bool(false)),
				},
			},
			{
				Config: providerBlock(server.URL) + `
resource "centoculus_monitor" "shop" {
  name             = "Shop (prod)"
  type             = "http"
  target           = "https://shop.example.com"
  interval_seconds = 30
  locations        = ["eu"]
  paused           = true
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("centoculus_monitor.shop", tfjsonpath.New("name"), knownvalue.StringExact("Shop (prod)")),
					statecheck.ExpectKnownValue("centoculus_monitor.shop", tfjsonpath.New("status"), knownvalue.StringExact("paused")),
					statecheck.ExpectKnownValue("centoculus_monitor.shop", tfjsonpath.New("locations"), knownvalue.ListExact([]knownvalue.Check{knownvalue.StringExact("eu")})),
				},
			},
			{
				ResourceName:            "centoculus_monitor.shop",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"options_json"},
			},
		},
	})

	if len(api.monitors) != 0 {
		t.Fatalf("monitors left after destroy: %v", api.monitors)
	}
}

func TestAccHeartbeatTargetIsSetByCentoculus(t *testing.T) {
	_, server := newFakeAPI(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: providerBlock(server.URL) + `
resource "centoculus_monitor" "backup" {
  name = "Nightly backup"
  type = "heartbeat"
}
`,
			Check: resource.TestMatchResourceAttr("centoculus_monitor.backup", "target", regexpMust(`^https://app\.centoculus\.com/hb/`)),
		}},
	})
}

func TestAccStatusPageWithMaintenance(t *testing.T) {
	api, server := newFakeAPI(t)

	config := func(title, ends string) string {
		return providerBlock(server.URL) + fmt.Sprintf(`
resource "centoculus_monitor" "shop" {
  name   = "Shop"
  type   = "http"
  target = "https://shop.example.com"
}

resource "centoculus_status_page" "public" {
  slug  = "acme"
  title = %q
  monitors = [
    { id = centoculus_monitor.shop.id, display_name = "Web shop", group = "Customers" },
  ]
}

resource "centoculus_maintenance" "db" {
  status_page_id = centoculus_status_page.public.id
  title          = "Database upgrade"
  body           = "Short interruptions possible."
  starts_at      = "2026-12-20T02:00:00Z"
  ends_at        = %q
}
`, title, ends)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config("Acme status", "2026-12-20T03:00:00Z"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("centoculus_status_page.public", tfjsonpath.New("url"), knownvalue.StringExact("https://app.centoculus.com/s/acme")),
					statecheck.ExpectKnownValue("centoculus_status_page.public", tfjsonpath.New("monitors").AtSliceIndex(0).AtMapKey("display_name"), knownvalue.StringExact("Web shop")),
					statecheck.ExpectKnownValue("centoculus_maintenance.db", tfjsonpath.New("kind"), knownvalue.StringExact("maintenance")),
					// Written back as "…T02:00:00.000000Z", kept as configured.
					statecheck.ExpectKnownValue("centoculus_maintenance.db", tfjsonpath.New("starts_at"), knownvalue.StringExact("2026-12-20T02:00:00Z")),
				},
			},
			{
				Config: config("Acme systems", "2026-12-20T04:00:00Z"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("centoculus_status_page.public", tfjsonpath.New("title"), knownvalue.StringExact("Acme systems")),
					statecheck.ExpectKnownValue("centoculus_maintenance.db", tfjsonpath.New("ends_at"), knownvalue.StringExact("2026-12-20T04:00:00Z")),
				},
			},
			{
				ResourceName:      "centoculus_status_page.public",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "centoculus_maintenance.db",
				ImportState:       true,
				ImportStateIdFunc: importID("centoculus_maintenance.db", "status_page_id", "id"),
				ImportStateVerify: true,
			},
		},
	})

	if len(api.statusPages) != 0 {
		t.Fatalf("status pages left after destroy: %v", api.statusPages)
	}
}

func TestAccNotificationChannel(t *testing.T) {
	_, server := newFakeAPI(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: providerBlock(server.URL) + `
resource "centoculus_notification_channel" "slack" {
  type   = "slack"
  name   = "Ops Slack"
  config = { url = "https://hooks.slack.com/services/T000/B000/XXXX" }
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("centoculus_notification_channel.slack", tfjsonpath.New("events"), knownvalue.Null()),
					statecheck.ExpectKnownValue("centoculus_notification_channel.slack", tfjsonpath.New("is_active"), knownvalue.Bool(true)),
				},
			},
			{
				Config: providerBlock(server.URL) + `
resource "centoculus_notification_channel" "slack" {
  type      = "slack"
  name      = "Ops Slack"
  config    = { url = "https://hooks.slack.com/services/T000/B000/XXXX" }
  events    = ["down", "recovered"]
  is_active = false
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("centoculus_notification_channel.slack", tfjsonpath.New("events"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue("centoculus_notification_channel.slack", tfjsonpath.New("is_active"), knownvalue.Bool(false)),
				},
			},
			{
				ResourceName:            "centoculus_notification_channel.slack",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"config"},
			},
		},
	})
}

func TestAccDataSources(t *testing.T) {
	_, server := newFakeAPI(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: providerBlock(server.URL) + `
data "centoculus_locations" "all" {}
data "centoculus_monitor_types" "all" {}
`,
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue("data.centoculus_locations.all", tfjsonpath.New("codes"), knownvalue.ListExact([]knownvalue.Check{knownvalue.StringExact("eu"), knownvalue.StringExact("ca")})),
				statecheck.ExpectKnownValue("data.centoculus_monitor_types.all", tfjsonpath.New("types").AtSliceIndex(1).AtMapKey("available"), knownvalue.Bool(false)),
			},
		}},
	})
}

func TestAccMissingTokenIsReported(t *testing.T) {
	t.Setenv("CENTOCULUS_TOKEN", "")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      `data "centoculus_locations" "all" {}`,
			ExpectError: regexpMust(`Missing Centoculus API token`),
		}},
	})
}
