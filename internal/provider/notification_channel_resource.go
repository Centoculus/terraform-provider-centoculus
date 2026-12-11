package provider

import (
	"context"
	"strconv"

	"github.com/centoculus/terraform-provider-centoculus/internal/client"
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
	_ resource.Resource                = (*notificationChannelResource)(nil)
	_ resource.ResourceWithImportState = (*notificationChannelResource)(nil)
)

// NewNotificationChannelResource is the centoculus_notification_channel resource.
func NewNotificationChannelResource() resource.Resource {
	return &notificationChannelResource{}
}

type notificationChannelResource struct {
	api *client.Client
}

type notificationChannelModel struct {
	ID         types.String `tfsdk:"id"`
	CustomerID types.Int64  `tfsdk:"customer_id"`
	Type       types.String `tfsdk:"type"`
	Name       types.String `tfsdk:"name"`
	Config     types.Map    `tfsdk:"config"`
	Events     types.List   `tfsdk:"events"`
	IsActive   types.Bool   `tfsdk:"is_active"`
	MonitorIDs types.List   `tfsdk:"monitor_ids"`
	ServerIDs  types.List   `tfsdk:"server_ids"`
}

func (r *notificationChannelResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_notification_channel"
}

func (r *notificationChannelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Where alerts go: e-mail, Slack, Microsoft Teams, Discord, Google Chat, Mattermost, Telegram, Pushover, webhook, SMS or voice call.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Numeric id of the channel.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"customer_id": schema.Int64Attribute{
				MarkdownDescription: "Partner and admin accounts only: the customer the channel belongs to.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplaceIfConfigured(), int64planmodifier.UseStateForUnknown()},
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "`email`, `slack`, `teams`, `discord`, `google_chat`, `mattermost`, `telegram`, `pushover`, `webhook`, `sms` or `voice`. Changing it replaces the channel.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the channel.",
				Required:            true,
			},
			"config": schema.MapAttribute{
				MarkdownDescription: "Settings of the type, e.g. `{ email = \"ops@example.com\" }`, `{ url = \"https://hooks.slack.com/…\" }`, `{ number = \"+4917…\" }`. Sent on create and update; not read back (the API masks secrets).",
				ElementType:         types.StringType,
				Required:            true,
				Sensitive:           true,
			},
			"events": schema.ListAttribute{
				MarkdownDescription: "Events the channel is told about (`down`, `recovered`, `slow`, `server_disk` …). Leave out for every event, also ones added later.",
				ElementType:         types.StringType,
				Optional:            true,
			},
			"is_active": schema.BoolAttribute{
				MarkdownDescription: "Alerts are sent through the channel.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"monitor_ids": schema.ListAttribute{
				MarkdownDescription: "Limit the channel to these monitors (UUIDs). Without monitor_ids and server_ids it covers everything.",
				ElementType:         types.StringType,
				Optional:            true,
			},
			"server_ids": schema.ListAttribute{
				MarkdownDescription: "Limit the channel to these servers (UUIDs).",
				ElementType:         types.StringType,
				Optional:            true,
			},
		},
	}
}

func (r *notificationChannelResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.api = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *notificationChannelResource) body(ctx context.Context, plan notificationChannelModel, creating bool, resp *resource.CreateResponse, update *resource.UpdateResponse) map[string]any {
	config := map[string]string{}
	diags := plan.Config.ElementsAs(ctx, &config, false)
	if resp != nil {
		resp.Diagnostics.Append(diags...)
	} else if update != nil {
		update.Diagnostics.Append(diags...)
	}

	body := map[string]any{
		"name":        plan.Name.ValueString(),
		"config":      config,
		"is_active":   plan.IsActive.ValueBool(),
		"monitor_ids": []string{},
		"server_ids":  []string{},
		"events":      nil,
	}
	if creating {
		body["type"] = plan.Type.ValueString()
		if value := int64Pointer(plan.CustomerID); value != nil {
			body["customer_id"] = *value
		}
	}
	if !plan.Events.IsNull() {
		var events []string
		plan.Events.ElementsAs(ctx, &events, false)
		body["events"] = events
	}
	if !plan.MonitorIDs.IsNull() {
		var ids []string
		plan.MonitorIDs.ElementsAs(ctx, &ids, false)
		body["monitor_ids"] = ids
	}
	if !plan.ServerIDs.IsNull() {
		var ids []string
		plan.ServerIDs.ElementsAs(ctx, &ids, false)
		body["server_ids"] = ids
	}

	return body
}

func (r *notificationChannelResource) apply(channel client.NotificationChannel, model *notificationChannelModel) {
	model.ID = types.StringValue(strconv.FormatInt(channel.ID, 10))
	model.Type = types.StringValue(channel.Type)
	model.Name = types.StringValue(channel.Name)
	model.IsActive = types.BoolValue(channel.IsActive)
	if channel.CustomerID != nil {
		model.CustomerID = types.Int64Value(*channel.CustomerID)
	}
	if channel.AllEvents {
		model.Events = types.ListNull(types.StringType)
	} else {
		model.Events = listOfStrings(channel.Events)
	}
	if len(channel.MonitorIDs) > 0 || !model.MonitorIDs.IsNull() {
		model.MonitorIDs = listOfStrings(channel.MonitorIDs)
	}
	if len(channel.ServerIDs) > 0 || !model.ServerIDs.IsNull() {
		model.ServerIDs = listOfStrings(channel.ServerIDs)
	}
}

func (r *notificationChannelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan notificationChannelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := r.body(ctx, plan, true, resp, nil)
	var channel client.NotificationChannel
	if err := r.api.Data(ctx, "POST", "/notification-channels", body, &channel); err != nil {
		apiError(&resp.Diagnostics, "creating the notification channel", err)
		return
	}

	r.apply(channel, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *notificationChannelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state notificationChannelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var channel client.NotificationChannel
	if err := r.api.Data(ctx, "GET", "/notification-channels/"+state.ID.ValueString(), nil, &channel); err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		apiError(&resp.Diagnostics, "reading the notification channel", err)
		return
	}

	r.apply(channel, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *notificationChannelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state notificationChannelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := r.body(ctx, plan, false, nil, resp)
	var channel client.NotificationChannel
	if err := r.api.Data(ctx, "PUT", "/notification-channels/"+state.ID.ValueString(), body, &channel); err != nil {
		apiError(&resp.Diagnostics, "updating the notification channel", err)
		return
	}

	r.apply(channel, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *notificationChannelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state notificationChannelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.api.Do(ctx, "DELETE", "/notification-channels/"+state.ID.ValueString(), nil, nil, nil); err != nil && !client.IsNotFound(err) {
		apiError(&resp.Diagnostics, "deleting the notification channel", err)
	}
}

// ImportState takes the channel id; config is not readable and must be set in the configuration afterwards.
func (r *notificationChannelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
