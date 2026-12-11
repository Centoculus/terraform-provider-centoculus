package provider

import (
	"context"
	"strconv"

	"github.com/centoculus/terraform-provider-centoculus/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*statusPageResource)(nil)
	_ resource.ResourceWithImportState = (*statusPageResource)(nil)
)

// NewStatusPageResource is the centoculus_status_page resource.
func NewStatusPageResource() resource.Resource {
	return &statusPageResource{}
}

type statusPageResource struct {
	api *client.Client
}

type statusPageModel struct {
	ID           types.String `tfsdk:"id"`
	CustomerID   types.Int64  `tfsdk:"customer_id"`
	Slug         types.String `tfsdk:"slug"`
	Title        types.String `tfsdk:"title"`
	Description  types.String `tfsdk:"description"`
	CustomDomain types.String `tfsdk:"custom_domain"`
	IsPublic     types.Bool   `tfsdk:"is_public"`
	Indexing     types.Bool   `tfsdk:"indexing"`
	Monitors     types.List   `tfsdk:"monitors"`
	URL          types.String `tfsdk:"url"`
}

type statusPageMonitorModel struct {
	ID          types.String `tfsdk:"id"`
	DisplayName types.String `tfsdk:"display_name"`
	Group       types.String `tfsdk:"group"`
}

var statusPageMonitorType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":           types.StringType,
	"display_name": types.StringType,
	"group":        types.StringType,
}}

func (r *statusPageResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_status_page"
}

func (r *statusPageResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "A public status page showing a selection of monitors.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Numeric id of the status page.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"customer_id": schema.Int64Attribute{
				MarkdownDescription: "Partner and admin accounts only: the customer the page belongs to.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplaceIfConfigured(), int64planmodifier.UseStateForUnknown()},
			},
			"slug": schema.StringAttribute{
				MarkdownDescription: "Address part of the page (lower-case letters, digits and dashes, 3–63 characters).",
				Required:            true,
			},
			"title": schema.StringAttribute{
				MarkdownDescription: "Title of the page.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Text below the title; links allowed.",
				Optional:            true,
			},
			"custom_domain": schema.StringAttribute{
				MarkdownDescription: "Own domain for the page, e.g. `status.example.com` (needs a DNS record, shown in the app).",
				Optional:            true,
			},
			"is_public": schema.BoolAttribute{
				MarkdownDescription: "Reachable without signing in.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"indexing": schema.BoolAttribute{
				MarkdownDescription: "Search engines may list the page.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"monitors": schema.ListNestedAttribute{
				MarkdownDescription: "Monitors shown on the page, in this order.",
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":           schema.StringAttribute{Required: true, MarkdownDescription: "Monitor UUID (`centoculus_monitor.x.id`)."},
						"display_name": schema.StringAttribute{Optional: true, MarkdownDescription: "Name shown instead of the monitor's own."},
						"group":        schema.StringAttribute{Optional: true, MarkdownDescription: "Group heading on the page."},
					},
				},
			},
			"url": schema.StringAttribute{
				MarkdownDescription: "Address of the page.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *statusPageResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.api = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *statusPageResource) body(ctx context.Context, plan statusPageModel, creating bool) map[string]any {
	body := map[string]any{
		"slug":          plan.Slug.ValueString(),
		"title":         plan.Title.ValueString(),
		"description":   stringPointer(plan.Description),
		"custom_domain": stringPointer(plan.CustomDomain),
		"is_public":     plan.IsPublic.ValueBool(),
		"indexing":      plan.Indexing.ValueBool(),
	}
	if creating {
		if value := int64Pointer(plan.CustomerID); value != nil {
			body["customer_id"] = *value
		}
	}

	monitors := []map[string]any{}
	if !plan.Monitors.IsNull() && !plan.Monitors.IsUnknown() {
		var items []statusPageMonitorModel
		plan.Monitors.ElementsAs(ctx, &items, false)
		for _, item := range items {
			monitors = append(monitors, map[string]any{"id": item.ID.ValueString(), "display_name": stringPointer(item.DisplayName), "group": stringPointer(item.Group)})
		}
	}
	body["monitors"] = monitors

	return body
}

func (r *statusPageResource) apply(page client.StatusPage, model *statusPageModel) {
	model.ID = types.StringValue(strconv.FormatInt(page.ID, 10))
	model.Slug = types.StringValue(page.Slug)
	model.Title = types.StringValue(page.Title)
	model.Description = stringValue(page.Description)
	model.CustomDomain = stringValue(page.CustomDomain)
	model.IsPublic = types.BoolValue(page.IsPublic)
	model.Indexing = types.BoolValue(page.Indexing)
	if page.CustomerID != nil {
		model.CustomerID = types.Int64Value(*page.CustomerID)
	}
	model.URL = types.StringNull()
	for _, key := range []string{"custom", "subdomain", "path"} {
		if value := page.URLs[key]; value != nil && *value != "" {
			model.URL = types.StringValue(*value)
			break
		}
	}

	// Without monitors in the configuration and none on the page, the attribute stays null.
	if len(page.Monitors) == 0 && model.Monitors.IsNull() {
		return
	}
	values := make([]attr.Value, 0, len(page.Monitors))
	for _, monitor := range page.Monitors {
		values = append(values, types.ObjectValueMust(statusPageMonitorType.AttrTypes, map[string]attr.Value{
			"id":           types.StringValue(monitor.ID),
			"display_name": stringValue(monitor.DisplayName),
			"group":        stringValue(monitor.Group),
		}))
	}
	model.Monitors = types.ListValueMust(statusPageMonitorType, values)
}

func (r *statusPageResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan statusPageModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var page client.StatusPage
	if err := r.api.Data(ctx, "POST", "/status-pages", r.body(ctx, plan, true), &page); err != nil {
		apiError(&resp.Diagnostics, "creating the status page", err)
		return
	}
	// The answer of a new page may come without its monitors: read it whole.
	if err := r.api.Data(ctx, "GET", "/status-pages/"+strconv.FormatInt(page.ID, 10), nil, &page); err != nil {
		apiError(&resp.Diagnostics, "reading the new status page", err)
		return
	}

	r.apply(page, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *statusPageResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state statusPageModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var page client.StatusPage
	if err := r.api.Data(ctx, "GET", "/status-pages/"+state.ID.ValueString(), nil, &page); err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		apiError(&resp.Diagnostics, "reading the status page", err)
		return
	}

	r.apply(page, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *statusPageResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state statusPageModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	var page client.StatusPage
	if err := r.api.Data(ctx, "PUT", "/status-pages/"+id, r.body(ctx, plan, false), &page); err != nil {
		apiError(&resp.Diagnostics, "updating the status page", err)
		return
	}
	if err := r.api.Data(ctx, "GET", "/status-pages/"+id, nil, &page); err != nil {
		apiError(&resp.Diagnostics, "reading the status page", err)
		return
	}

	r.apply(page, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *statusPageResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state statusPageModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.api.Do(ctx, "DELETE", "/status-pages/"+state.ID.ValueString(), nil, nil, nil); err != nil && !client.IsNotFound(err) {
		apiError(&resp.Diagnostics, "deleting the status page", err)
	}
}

func (r *statusPageResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
