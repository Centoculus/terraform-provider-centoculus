package provider

import (
	"context"
	"encoding/json"

	"github.com/centoculus/terraform-provider-centoculus/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*monitorResource)(nil)
	_ resource.ResourceWithImportState = (*monitorResource)(nil)
)

// NewMonitorResource is the centoculus_monitor resource.
func NewMonitorResource() resource.Resource {
	return &monitorResource{}
}

type monitorResource struct {
	api *client.Client
}

type monitorModel struct {
	ID              types.String `tfsdk:"id"`
	CustomerID      types.Int64  `tfsdk:"customer_id"`
	Name            types.String `tfsdk:"name"`
	Type            types.String `tfsdk:"type"`
	Target          types.String `tfsdk:"target"`
	IntervalSeconds types.Int64  `tfsdk:"interval_seconds"`
	Locations       types.List   `tfsdk:"locations"`
	OptionsJSON     types.String `tfsdk:"options_json"`
	Paused          types.Bool   `tfsdk:"paused"`
	Status          types.String `tfsdk:"status"`
}

func (r *monitorResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor"
}

func (r *monitorResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "A monitor: website, API, port, DNS, certificate, heartbeat … The data source `centoculus_monitor_types` lists the types and `centoculus_locations` the check locations.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the monitor.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"customer_id": schema.Int64Attribute{
				MarkdownDescription: "Partner and admin accounts only: the customer the monitor belongs to. Leave out with a customer's own token.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplaceIfConfigured(), int64planmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name shown in the app and in alerts.",
				Required:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Monitor type, e.g. `http`, `keyword`, `ping`, `port`, `dns`, `ssl`, `heartbeat`. Changing it replaces the monitor.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"target": schema.StringAttribute{
				MarkdownDescription: "URL, host name or address, depending on the type. For heartbeats the URL to call (set by Centoculus).",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"interval_seconds": schema.Int64Attribute{
				MarkdownDescription: "Seconds between checks; the plan sets the minimum. Defaults to the account's default.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"locations": schema.ListAttribute{
				MarkdownDescription: "Check location codes (data source `centoculus_locations`). Defaults to the account's default locations.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.List{listplanmodifier.UseStateForUnknown()},
			},
			"options_json": schema.StringAttribute{
				MarkdownDescription: "Type-specific options as JSON (`jsonencode({ keyword = \"Welcome\" })`), see `centoculus_monitor_types`. Sent on create and update; changes made in the app are not detected.",
				Optional:            true,
			},
			"paused": schema.BoolAttribute{
				MarkdownDescription: "Paused: no checks, no alerts.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Current status: `pending`, `up`, `degraded`, `down` or `paused`.",
				Computed:            true,
			},
		},
	}
}

func (r *monitorResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.api = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *monitorResource) body(ctx context.Context, plan monitorModel, creating bool, resp *[]any) map[string]any {
	body := map[string]any{"name": plan.Name.ValueString()}
	if creating {
		body["type"] = plan.Type.ValueString()
		if value := int64Pointer(plan.CustomerID); value != nil {
			body["customer_id"] = *value
		}
	}
	if value := stringPointer(plan.Target); value != nil {
		body["target"] = *value
	}
	if value := int64Pointer(plan.IntervalSeconds); value != nil {
		body["interval_seconds"] = *value
	}
	if !plan.Locations.IsNull() && !plan.Locations.IsUnknown() {
		var codes []string
		plan.Locations.ElementsAs(ctx, &codes, false)
		body["locations"] = codes
	}
	if value := stringPointer(plan.OptionsJSON); value != nil && *value != "" {
		var options map[string]any
		if err := json.Unmarshal([]byte(*value), &options); err != nil {
			*resp = append(*resp, err)
		}
		body["options"] = options
	}

	return body
}

func (r *monitorResource) apply(monitor client.Monitor, model *monitorModel) {
	model.ID = types.StringValue(monitor.ID)
	model.Name = types.StringValue(monitor.Name)
	model.Type = types.StringValue(monitor.Type)
	model.Target = stringValue(monitor.Target)
	model.Status = types.StringValue(monitor.Status)
	model.Paused = types.BoolValue(monitor.IsPaused)
	if monitor.CustomerID != nil {
		model.CustomerID = types.Int64Value(*monitor.CustomerID)
	} else {
		model.CustomerID = types.Int64Null()
	}
	if monitor.IntervalSeconds != nil {
		model.IntervalSeconds = types.Int64Value(*monitor.IntervalSeconds)
	} else {
		model.IntervalSeconds = types.Int64Null()
	}
	model.Locations = listOfStrings(monitor.LocationCodes)
}

func (r *monitorResource) setPaused(ctx context.Context, id string, paused bool) (client.Monitor, error) {
	var monitor client.Monitor
	if paused {
		return monitor, r.api.Data(ctx, "POST", "/monitors/"+id+"/pause", map[string]any{"duration": "manual"}, &monitor)
	}

	return monitor, r.api.Data(ctx, "POST", "/monitors/"+id+"/resume", map[string]any{}, &monitor)
}

func (r *monitorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan monitorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var problems []any
	body := r.body(ctx, plan, true, &problems)
	if len(problems) > 0 {
		resp.Diagnostics.AddAttributeError(path.Root("options_json"), "Invalid options_json", "options_json must be a JSON object.")
		return
	}

	var monitor client.Monitor
	if err := r.api.Data(ctx, "POST", "/monitors", body, &monitor); err != nil {
		apiError(&resp.Diagnostics, "creating the monitor", err)
		return
	}

	if plan.Paused.ValueBool() {
		paused, err := r.setPaused(ctx, monitor.ID, true)
		if err != nil {
			apiError(&resp.Diagnostics, "pausing the monitor", err)
		} else {
			monitor = paused
		}
	}

	r.apply(monitor, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *monitorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state monitorModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var monitor client.Monitor
	if err := r.api.Data(ctx, "GET", "/monitors/"+state.ID.ValueString(), nil, &monitor); err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		apiError(&resp.Diagnostics, "reading the monitor", err)
		return
	}

	r.apply(monitor, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *monitorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state monitorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var problems []any
	body := r.body(ctx, plan, false, &problems)
	if len(problems) > 0 {
		resp.Diagnostics.AddAttributeError(path.Root("options_json"), "Invalid options_json", "options_json must be a JSON object.")
		return
	}

	id := state.ID.ValueString()
	var monitor client.Monitor
	if err := r.api.Data(ctx, "PUT", "/monitors/"+id, body, &monitor); err != nil {
		apiError(&resp.Diagnostics, "updating the monitor", err)
		return
	}

	if plan.Paused.ValueBool() != monitor.IsPaused {
		changed, err := r.setPaused(ctx, id, plan.Paused.ValueBool())
		if err != nil {
			apiError(&resp.Diagnostics, "pausing or resuming the monitor", err)
			return
		}
		monitor = changed
	}

	r.apply(monitor, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *monitorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state monitorModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.api.Do(ctx, "DELETE", "/monitors/"+state.ID.ValueString(), nil, nil, nil); err != nil && !client.IsNotFound(err) {
		apiError(&resp.Diagnostics, "deleting the monitor", err)
	}
}

func (r *monitorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
