package provider

import (
	"context"

	"github.com/centoculus/terraform-provider-centoculus/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// NewLocationsDataSource is the centoculus_locations data source.
func NewLocationsDataSource() datasource.DataSource {
	return &locationsDataSource{}
}

type locationsDataSource struct {
	api *client.Client
}

type locationModel struct {
	Code    types.String `tfsdk:"code"`
	Name    types.String `tfsdk:"name"`
	Country types.String `tfsdk:"country"`
}

type locationsModel struct {
	ID        types.String    `tfsdk:"id"`
	Locations []locationModel `tfsdk:"locations"`
	Codes     types.List      `tfsdk:"codes"`
}

func (d *locationsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_locations"
}

func (d *locationsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The check locations monitors can run from.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, MarkdownDescription: "Always `locations`."},
			"codes": schema.ListAttribute{
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Codes of all locations, for `centoculus_monitor.locations`.",
			},
			"locations": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Every location with code, name and country.",
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"code":    schema.StringAttribute{Computed: true},
					"name":    schema.StringAttribute{Computed: true},
					"country": schema.StringAttribute{Computed: true},
				}},
			},
		},
	}
}

func (d *locationsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.api = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (d *locationsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	var locations []client.Location
	if err := d.api.Data(ctx, "GET", "/locations", nil, &locations); err != nil {
		apiError(&resp.Diagnostics, "reading the locations", err)
		return
	}

	state := locationsModel{ID: types.StringValue("locations")}
	codes := make([]string, 0, len(locations))
	for _, location := range locations {
		state.Locations = append(state.Locations, locationModel{Code: types.StringValue(location.Code), Name: types.StringValue(location.Name), Country: types.StringValue(location.Country)})
		codes = append(codes, location.Code)
	}
	state.Codes = listOfStrings(codes)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// NewMonitorTypesDataSource is the centoculus_monitor_types data source.
func NewMonitorTypesDataSource() datasource.DataSource {
	return &monitorTypesDataSource{}
}

type monitorTypesDataSource struct {
	api *client.Client
}

type monitorTypeModel struct {
	Type      types.String `tfsdk:"type"`
	Name      types.String `tfsdk:"name"`
	Hint      types.String `tfsdk:"hint"`
	Available types.Bool   `tfsdk:"available"`
	Beta      types.Bool   `tfsdk:"beta"`
}

type monitorTypesModel struct {
	ID    types.String       `tfsdk:"id"`
	Types []monitorTypeModel `tfsdk:"types"`
}

func (d *monitorTypesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor_types"
}

func (d *monitorTypesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The monitor types of the account, and whether its plan includes them.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, MarkdownDescription: "Always `monitor_types`."},
			"types": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"type":      schema.StringAttribute{Computed: true, MarkdownDescription: "Value for `centoculus_monitor.type`."},
					"name":      schema.StringAttribute{Computed: true},
					"hint":      schema.StringAttribute{Computed: true},
					"available": schema.BoolAttribute{Computed: true, MarkdownDescription: "The plan includes it."},
					"beta":      schema.BoolAttribute{Computed: true},
				}},
			},
		},
	}
}

func (d *monitorTypesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.api = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (d *monitorTypesDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	var answer struct {
		Types []client.CheckType `json:"types"`
	}
	if err := d.api.Data(ctx, "GET", "/check-types", nil, &answer); err != nil {
		apiError(&resp.Diagnostics, "reading the monitor types", err)
		return
	}

	state := monitorTypesModel{ID: types.StringValue("monitor_types")}
	for _, kind := range answer.Types {
		state.Types = append(state.Types, monitorTypeModel{
			Type:      types.StringValue(kind.Type),
			Name:      types.StringValue(kind.Name),
			Hint:      stringValue(kind.Hint),
			Available: types.BoolValue(kind.Available),
			Beta:      types.BoolValue(kind.Beta),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}
