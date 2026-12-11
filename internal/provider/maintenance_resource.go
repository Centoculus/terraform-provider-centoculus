package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/centoculus/terraform-provider-centoculus/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*maintenanceResource)(nil)
	_ resource.ResourceWithImportState = (*maintenanceResource)(nil)
)

// NewMaintenanceResource is the centoculus_maintenance resource: a notice on a status page.
func NewMaintenanceResource() resource.Resource {
	return &maintenanceResource{}
}

type maintenanceResource struct {
	api *client.Client
}

type maintenanceModel struct {
	ID           types.String `tfsdk:"id"`
	StatusPageID types.String `tfsdk:"status_page_id"`
	Kind         types.String `tfsdk:"kind"`
	Title        types.String `tfsdk:"title"`
	Body         types.String `tfsdk:"body"`
	StartsAt     types.String `tfsdk:"starts_at"`
	EndsAt       types.String `tfsdk:"ends_at"`
}

func (r *maintenanceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_maintenance"
}

func (r *maintenanceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "A notice on a status page: planned maintenance (default), information or an incident report, shown from `starts_at` until `ends_at`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Numeric id of the notice.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"status_page_id": schema.StringAttribute{
				MarkdownDescription: "Status page the notice is shown on (`centoculus_status_page.x.id`). Changing it replaces the notice.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"kind": schema.StringAttribute{
				MarkdownDescription: "`maintenance`, `info` or `incident`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("maintenance"),
				Validators:          []validator.String{stringvalidator.OneOf("maintenance", "info", "incident")},
			},
			"title": schema.StringAttribute{
				MarkdownDescription: "Heading of the notice.",
				Required:            true,
			},
			"body": schema.StringAttribute{
				MarkdownDescription: "Text of the notice.",
				Optional:            true,
			},
			"starts_at": schema.StringAttribute{
				MarkdownDescription: "Start (RFC 3339, e.g. `2026-12-20T02:00:00Z`).",
				Required:            true,
				Validators:          []validator.String{rfc3339Validator{}},
			},
			"ends_at": schema.StringAttribute{
				MarkdownDescription: "End (RFC 3339); open-ended without.",
				Optional:            true,
				Validators:          []validator.String{rfc3339Validator{}},
			},
		},
	}
}

func (r *maintenanceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.api = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *maintenanceResource) body(plan maintenanceModel) map[string]any {
	return map[string]any{
		"kind":      plan.Kind.ValueString(),
		"title":     plan.Title.ValueString(),
		"body":      stringPointer(plan.Body),
		"starts_at": plan.StartsAt.ValueString(),
		"ends_at":   stringPointer(plan.EndsAt),
	}
}

// sameInstant keeps the configured spelling of a time the API writes differently ("…T02:00:00.000000Z").
func sameInstant(current types.String, answered *string) types.String {
	if answered == nil {
		return types.StringNull()
	}
	if !current.IsNull() && !current.IsUnknown() {
		a, errA := time.Parse(time.RFC3339Nano, current.ValueString())
		b, errB := time.Parse(time.RFC3339Nano, *answered)
		if errA == nil && errB == nil && a.Equal(b) {
			return current
		}
	}

	if parsed, err := time.Parse(time.RFC3339Nano, *answered); err == nil {
		return types.StringValue(parsed.UTC().Format(time.RFC3339))
	}

	return types.StringValue(*answered)
}

func (r *maintenanceResource) apply(notice client.Notice, model *maintenanceModel) {
	model.ID = types.StringValue(strconv.FormatInt(notice.ID, 10))
	model.Kind = types.StringValue(notice.Kind)
	model.Title = types.StringValue(notice.Title)
	model.Body = stringValue(notice.Body)
	model.StartsAt = sameInstant(model.StartsAt, &notice.StartsAt)
	model.EndsAt = sameInstant(model.EndsAt, notice.EndsAt)
}

func (r *maintenanceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan maintenanceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var notice client.Notice
	if err := r.api.Data(ctx, "POST", "/status-pages/"+plan.StatusPageID.ValueString()+"/notices", r.body(plan), &notice); err != nil {
		apiError(&resp.Diagnostics, "creating the notice", err)
		return
	}

	r.apply(notice, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *maintenanceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state maintenanceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// There is no single notice endpoint: the status page carries its notices.
	var page client.StatusPage
	if err := r.api.Data(ctx, "GET", "/status-pages/"+state.StatusPageID.ValueString(), nil, &page); err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		apiError(&resp.Diagnostics, "reading the status page of the notice", err)
		return
	}

	for _, notice := range page.Notices {
		if strconv.FormatInt(notice.ID, 10) == state.ID.ValueString() {
			r.apply(notice, &state)
			resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
			return
		}
	}

	resp.State.RemoveResource(ctx)
}

func (r *maintenanceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state maintenanceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var notice client.Notice
	if err := r.api.Data(ctx, "PUT", "/status-pages/"+state.StatusPageID.ValueString()+"/notices/"+state.ID.ValueString(), r.body(plan), &notice); err != nil {
		apiError(&resp.Diagnostics, "updating the notice", err)
		return
	}

	r.apply(notice, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *maintenanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state maintenanceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.api.Do(ctx, "DELETE", "/status-pages/"+state.StatusPageID.ValueString()+"/notices/"+state.ID.ValueString(), nil, nil, nil); err != nil && !client.IsNotFound(err) {
		apiError(&resp.Diagnostics, "deleting the notice", err)
	}
}

// ImportState takes "<status_page_id>/<notice_id>".
func (r *maintenanceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid import id", fmt.Sprintf("Expected \"<status_page_id>/<notice_id>\", got %q.", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("status_page_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

type rfc3339Validator struct{}

func (v rfc3339Validator) Description(_ context.Context) string {
	return "must be an RFC 3339 time, e.g. 2026-12-20T02:00:00Z"
}

func (v rfc3339Validator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v rfc3339Validator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := time.Parse(time.RFC3339, req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid time", "The value must be an RFC 3339 time, e.g. 2026-12-20T02:00:00Z.")
	}
}
