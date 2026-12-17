// Package provider implements the Centoculus Terraform provider.
package provider

import (
	"context"
	"os"

	"github.com/centoculus/terraform-provider-centoculus/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = (*centoculusProvider)(nil)

type centoculusProvider struct {
	version string
}

type providerModel struct {
	Token   types.String `tfsdk:"token"`
	BaseURL types.String `tfsdk:"base_url"`
}

// New returns the provider factory.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &centoculusProvider{version: version}
	}
}

func (p *centoculusProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "centoculus"
	resp.Version = p.version
}

func (p *centoculusProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage [Centoculus](https://centoculus.com) monitors, status pages, notification channels and maintenance notices as code.",
		Attributes: map[string]schema.Attribute{
			"token": schema.StringAttribute{
				MarkdownDescription: "API token (My account → API tokens) with the scopes for the resources used, e.g. `monitors:write`, `status-pages:write`, `notifications:write`. Defaults to the `CENTOCULUS_TOKEN` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			"base_url": schema.StringAttribute{
				MarkdownDescription: "API address including `/api/v1`, for white-label and own domains. Defaults to `CENTOCULUS_BASE_URL` or `" + client.DefaultBaseURL + "`.",
				Optional:            true,
			},
		},
	}
}

func (p *centoculusProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	token := os.Getenv("CENTOCULUS_TOKEN")
	if !config.Token.IsNull() && !config.Token.IsUnknown() {
		token = config.Token.ValueString()
	}
	baseURL := os.Getenv("CENTOCULUS_BASE_URL")
	if !config.BaseURL.IsNull() && !config.BaseURL.IsUnknown() {
		baseURL = config.BaseURL.ValueString()
	}

	if token == "" {
		resp.Diagnostics.AddAttributeError(path.Root("token"), "Missing Centoculus API token",
			"Set the provider attribute \"token\" or the environment variable CENTOCULUS_TOKEN.")
		return
	}

	api := client.New(baseURL, token, "terraform-provider-centoculus/"+p.version)
	resp.DataSourceData = api
	resp.ResourceData = api
}

func (p *centoculusProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewMonitorResource,
		NewStatusPageResource,
		NewNotificationChannelResource,
		NewMaintenanceResource,
	}
}

func (p *centoculusProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewLocationsDataSource,
		NewMonitorTypesDataSource,
	}
}
