package provider

import (
	"context"
	"github.com/oapi-codegen/nullable"

	"github.com/cognitionai/terraform-provider-devin/internal/api"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &webhookIPAccessListResource{}

type webhookIPAccessListResource struct {
	client *Client
}

type webhookIPAccessListModel struct {
	IPRanges types.List `tfsdk:"ip_ranges"`
}

func NewWebhookIPAccessListResource() resource.Resource {
	return &webhookIPAccessListResource{}
}

func (r *webhookIPAccessListResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_webhook_ip_access_list"
}

func (r *webhookIPAccessListResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the enterprise webhook IP access list: extra CIDR ranges allowed only for incoming " +
			"automation webhook calls, in addition to the enterprise IP access list (devin_ip_access_list). " +
			"Webhook calls are checked only while the enterprise IP access list is non-empty, so these ranges have " +
			"no effect on their own. This is a singleton: only one should be declared per enterprise, and applying " +
			"it replaces the entire list. Destroying the resource clears the list.",
		Attributes: map[string]schema.Attribute{
			"ip_ranges": schema.ListAttribute{
				Description: "CIDR ranges allowed to send webhook calls to the enterprise, in addition to the enterprise IP access list. The API normalizes each entry, so use canonical CIDR notation (e.g. \"203.0.113.0/24\").",
				ElementType: types.StringType,
				Required:    true,
			},
		},
	}
}

func (r *webhookIPAccessListResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.client = req.ProviderData.(*Client)
}

func (r *webhookIPAccessListResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan webhookIPAccessListModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ranges := listToStrings(ctx, plan.IPRanges, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	var result api.WebhookIPAccessListResponse
	if err := r.client.Put(ctx, enterpriseWebhookIPAccessListPath, api.WebhookIPAccessListUpdateRequest{IPRanges: nullable.NewNullableWithValue(ranges)}, &result); err != nil {
		resp.Diagnostics.AddError("Failed to set webhook IP access list", err.Error())
		return
	}

	resp.Diagnostics.Append(mapWebhookIPAccessListToModel(ctx, result.IPRanges, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *webhookIPAccessListResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state webhookIPAccessListModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var result api.WebhookIPAccessListResponse
	err := r.client.Get(ctx, enterpriseWebhookIPAccessListPath, &result)
	if IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Failed to read webhook IP access list", err.Error())
		return
	}

	resp.Diagnostics.Append(mapWebhookIPAccessListToModel(ctx, result.IPRanges, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *webhookIPAccessListResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan webhookIPAccessListModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ranges := listToStrings(ctx, plan.IPRanges, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	var result api.WebhookIPAccessListResponse
	if err := r.client.Put(ctx, enterpriseWebhookIPAccessListPath, api.WebhookIPAccessListUpdateRequest{IPRanges: nullable.NewNullableWithValue(ranges)}, &result); err != nil {
		resp.Diagnostics.AddError("Failed to update webhook IP access list", err.Error())
		return
	}

	resp.Diagnostics.Append(mapWebhookIPAccessListToModel(ctx, result.IPRanges, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *webhookIPAccessListResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	// The endpoint has no DELETE; an explicit empty list clears the ranges
	// (an omitted ip_ranges would leave them unchanged).
	empty := []string{}
	if err := r.client.Put(ctx, enterpriseWebhookIPAccessListPath, api.WebhookIPAccessListUpdateRequest{IPRanges: nullable.NewNullableWithValue(empty)}, nil); err != nil && !IsNotFound(err) {
		resp.Diagnostics.AddError("Failed to clear webhook IP access list", err.Error())
	}
}

func mapWebhookIPAccessListToModel(ctx context.Context, ranges []string, model *webhookIPAccessListModel) diag.Diagnostics {
	list, diags := types.ListValueFrom(ctx, types.StringType, ranges)
	model.IPRanges = list
	return diags
}
