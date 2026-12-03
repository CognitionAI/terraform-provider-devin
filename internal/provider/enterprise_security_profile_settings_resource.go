package provider

import (
	"context"

	"github.com/cognitionai/terraform-provider-devin/internal/api"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/oapi-codegen/nullable"
)

var _ resource.Resource = &enterpriseSecurityProfileSettingsResource{}
var _ resource.ResourceWithValidateConfig = &enterpriseSecurityProfileSettingsResource{}

type enterpriseSecurityProfileSettingsResource struct {
	client *Client
}

type enterpriseSecurityProfileDefaultModel struct {
	Selection types.String `tfsdk:"selection"`
	ProfileID types.String `tfsdk:"profile_id"`
}

type enterpriseSecurityProfileSettingsModel struct {
	Default *enterpriseSecurityProfileDefaultModel `tfsdk:"default"`
}

func NewEnterpriseSecurityProfileSettingsResource() resource.Resource {
	return &enterpriseSecurityProfileSettingsResource{}
}

func (r *enterpriseSecurityProfileSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_enterprise_security_profile_settings"
}

func (r *enterpriseSecurityProfileSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the enterprise's default security-profile selection. This is a singleton: only one " +
			"should be declared per enterprise. Only enterprise-owned profiles may be pinned. Destroying the resource " +
			"resets `default` to `none`.",
		Attributes: map[string]schema.Attribute{
			"default": schema.SingleNestedAttribute{
				Description: "Default security-profile binding for the enterprise.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"selection": schema.StringAttribute{
						Description: "Default binding selection: `none` (no enterprise default) or `profile` (pin `profile_id`).",
						Required:    true,
						Validators: []validator.String{
							stringvalidator.OneOf("none", "profile"),
						},
					},
					"profile_id": schema.StringAttribute{
						Description: "ID of an enterprise-owned security profile to pin. Required when `selection` is `profile`; must be omitted otherwise.",
						Optional:    true,
					},
				},
			},
		},
	}
}

func (r *enterpriseSecurityProfileSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.client = req.ProviderData.(*Client)
}

func (r *enterpriseSecurityProfileSettingsResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config enterpriseSecurityProfileSettingsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() || config.Default == nil {
		return
	}
	validateDefaultBinding(path.Root("default"), config.Default.Selection, config.Default.ProfileID, &resp.Diagnostics)
}

func buildEnterpriseDefaultSelection(m *enterpriseSecurityProfileDefaultModel) nullable.Nullable[api.EnterpriseSecurityProfileDefaultSelection] {
	if m == nil {
		return nullable.Nullable[api.EnterpriseSecurityProfileDefaultSelection]{}
	}
	sel := api.EnterpriseSecurityProfileDefaultSelection{
		Selection: api.EnterpriseSecurityProfileDefaultSelectionSelection(m.Selection.ValueString()),
		ProfileID: optionalStringFrom(m.ProfileID),
	}
	return nullable.NewNullableWithValue(sel)
}

func mapEnterpriseDefaultState(s api.EnterpriseSecurityProfileDefaultState) *enterpriseSecurityProfileDefaultModel {
	return &enterpriseSecurityProfileDefaultModel{
		Selection: types.StringValue(string(s.Selection)),
		ProfileID: stringFromNullable(s.ProfileID),
	}
}

func (r *enterpriseSecurityProfileSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan enterpriseSecurityProfileSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := api.EnterpriseSecurityProfileSettingsUpdateRequest{
		Default: buildEnterpriseDefaultSelection(plan.Default),
	}

	var result api.EnterpriseSecurityProfileSettingsResponse
	if err := r.client.Patch(ctx, enterpriseSecurityProfileSettingsPath, body, &result); err != nil {
		resp.Diagnostics.AddError("Failed to configure enterprise security profile settings", err.Error())
		return
	}

	plan.Default = mapEnterpriseDefaultState(result.Default)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *enterpriseSecurityProfileSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state enterpriseSecurityProfileSettingsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var result api.EnterpriseSecurityProfileSettingsResponse
	err := r.client.Get(ctx, enterpriseSecurityProfileSettingsPath, &result)
	if IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Failed to read enterprise security profile settings", err.Error())
		return
	}

	state.Default = mapEnterpriseDefaultState(result.Default)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *enterpriseSecurityProfileSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan enterpriseSecurityProfileSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := api.EnterpriseSecurityProfileSettingsUpdateRequest{
		Default: buildEnterpriseDefaultSelection(plan.Default),
	}

	var result api.EnterpriseSecurityProfileSettingsResponse
	if err := r.client.Patch(ctx, enterpriseSecurityProfileSettingsPath, body, &result); err != nil {
		resp.Diagnostics.AddError("Failed to update enterprise security profile settings", err.Error())
		return
	}

	plan.Default = mapEnterpriseDefaultState(result.Default)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *enterpriseSecurityProfileSettingsResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	body := api.EnterpriseSecurityProfileSettingsUpdateRequest{
		Default: nullable.NewNullableWithValue(api.EnterpriseSecurityProfileDefaultSelection{
			Selection: "none",
		}),
	}

	var result api.EnterpriseSecurityProfileSettingsResponse
	if err := r.client.Patch(ctx, enterpriseSecurityProfileSettingsPath, body, &result); err != nil && !IsNotFound(err) {
		resp.Diagnostics.AddError("Failed to reset enterprise security profile settings", err.Error())
	}
}
