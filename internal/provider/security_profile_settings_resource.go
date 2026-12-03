package provider

import (
	"context"

	"github.com/cognitionai/terraform-provider-devin/internal/api"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/oapi-codegen/nullable"
)

var _ resource.Resource = &securityProfileSettingsResource{}
var _ resource.ResourceWithImportState = &securityProfileSettingsResource{}
var _ resource.ResourceWithValidateConfig = &securityProfileSettingsResource{}

type securityProfileSettingsResource struct {
	client *Client
}

type securityProfileDefaultModel struct {
	Selection    types.String `tfsdk:"selection"`
	ProfileID    types.String `tfsdk:"profile_id"`
	ProfileScope types.String `tfsdk:"profile_scope"`
}

var securityProfileDefaultAttrTypes = map[string]attr.Type{
	"selection":     types.StringType,
	"profile_id":    types.StringType,
	"profile_scope": types.StringType,
}

type securityProfileSettingsModel struct {
	OrgID              types.String `tfsdk:"org_id"`
	Default            types.Object `tfsdk:"default"`
	AutomationsDefault types.Object `tfsdk:"automations_default"`
}

func NewSecurityProfileSettingsResource() resource.Resource {
	return &securityProfileSettingsResource{}
}

func (r *securityProfileSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_security_profile_settings"
}

func securityProfileDefaultSchemaAttribute(description string) schema.SingleNestedAttribute {
	inheritDefault := types.ObjectValueMust(securityProfileDefaultAttrTypes, map[string]attr.Value{
		"selection":     types.StringValue("inherit"),
		"profile_id":    types.StringNull(),
		"profile_scope": types.StringNull(),
	})
	return schema.SingleNestedAttribute{
		Description: description + " Defaults to `{ selection = \"inherit\" }` when omitted.",
		Optional:    true,
		Computed:    true,
		Default:     objectdefault.StaticValue(inheritDefault),
		Attributes: map[string]schema.Attribute{
			"selection": schema.StringAttribute{
				Description: "Default binding selection: `inherit` (fall through to enterprise default), `none` (explicit opt-out), or `profile` (pin `profile_id`).",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.OneOf("inherit", "none", "profile"),
				},
			},
			"profile_id": schema.StringAttribute{
				Description: "ID of the security profile to pin (org-owned or enterprise-shared). Required when `selection` is `profile`; must be omitted otherwise.",
				Optional:    true,
			},
			"profile_scope": schema.StringAttribute{
				Description: "Owning scope (`org` or `enterprise`) of the pinned profile. Set only when `selection` is `profile`.",
				Computed:    true,
			},
		},
	}
}

func (r *securityProfileSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an organization's default security-profile selections. This is a singleton: only one " +
			"should be declared per organization. Destroying the resource resets both `default` and `automations_default` " +
			"to `inherit`.",
		Attributes: map[string]schema.Attribute{
			"org_id": schema.StringAttribute{
				Description: "Organization ID whose security-profile settings are managed.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"default":             securityProfileDefaultSchemaAttribute("Default security-profile binding for sessions in this organization."),
			"automations_default": securityProfileDefaultSchemaAttribute("Default security-profile binding for automation-triggered sessions in this organization."),
		},
	}
}

func (r *securityProfileSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.client = req.ProviderData.(*Client)
}

func validateOrgDefaultObject(ctx context.Context, attrPath path.Path, obj types.Object, diags *diag.Diagnostics) {
	if obj.IsNull() || obj.IsUnknown() {
		return
	}
	var sel securityProfileDefaultModel
	diags.Append(obj.As(ctx, &sel, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return
	}
	validateDefaultBinding(attrPath, sel.Selection, sel.ProfileID, diags)
}

func (r *securityProfileSettingsResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config securityProfileSettingsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	validateOrgDefaultObject(ctx, path.Root("default"), config.Default, &resp.Diagnostics)
	validateOrgDefaultObject(ctx, path.Root("automations_default"), config.AutomationsDefault, &resp.Diagnostics)
}

func buildOrgDefaultSelection(ctx context.Context, obj types.Object, diags *diag.Diagnostics) nullable.Nullable[api.SecurityProfileDefaultSelection] {
	if obj.IsNull() || obj.IsUnknown() {
		return nullable.Nullable[api.SecurityProfileDefaultSelection]{}
	}
	var m securityProfileDefaultModel
	diags.Append(obj.As(ctx, &m, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nullable.Nullable[api.SecurityProfileDefaultSelection]{}
	}
	sel := api.SecurityProfileDefaultSelection{
		Selection: api.SecurityProfileDefaultSelectionSelection(m.Selection.ValueString()),
		ProfileID: optionalStringFrom(m.ProfileID),
	}
	return nullable.NewNullableWithValue(sel)
}

func mapOrgDefaultState(ctx context.Context, s api.SecurityProfileDefaultState, diags *diag.Diagnostics) types.Object {
	obj, d := types.ObjectValueFrom(ctx, securityProfileDefaultAttrTypes, securityProfileDefaultModel{
		Selection:    types.StringValue(string(s.Selection)),
		ProfileID:    stringFromNullable(s.ProfileID),
		ProfileScope: stringFromNullableEnum(s.ProfileScope),
	})
	diags.Append(d...)
	return obj
}

func (r *securityProfileSettingsResource) apply(ctx context.Context, plan *securityProfileSettingsModel, action string, diags *diag.Diagnostics) {
	body := api.SecurityProfileSettingsUpdateRequest{
		Default:            buildOrgDefaultSelection(ctx, plan.Default, diags),
		AutomationsDefault: buildOrgDefaultSelection(ctx, plan.AutomationsDefault, diags),
	}
	if diags.HasError() {
		return
	}

	var result api.SecurityProfileSettingsResponse
	if err := r.client.Patch(ctx, orgSecurityProfileSettingsPath(plan.OrgID.ValueString()), body, &result); err != nil {
		diags.AddError("Failed to "+action+" security profile settings", err.Error())
		return
	}

	plan.Default = mapOrgDefaultState(ctx, result.Default, diags)
	plan.AutomationsDefault = mapOrgDefaultState(ctx, result.AutomationsDefault, diags)
}

func (r *securityProfileSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan securityProfileSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.apply(ctx, &plan, "configure", &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *securityProfileSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state securityProfileSettingsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var result api.SecurityProfileSettingsResponse
	err := r.client.Get(ctx, orgSecurityProfileSettingsPath(state.OrgID.ValueString()), &result)
	if IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Failed to read security profile settings", err.Error())
		return
	}

	state.Default = mapOrgDefaultState(ctx, result.Default, &resp.Diagnostics)
	state.AutomationsDefault = mapOrgDefaultState(ctx, result.AutomationsDefault, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *securityProfileSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan securityProfileSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.apply(ctx, &plan, "update", &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *securityProfileSettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state securityProfileSettingsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	inherit := nullable.NewNullableWithValue(api.SecurityProfileDefaultSelection{
		Selection: "inherit",
	})
	body := api.SecurityProfileSettingsUpdateRequest{
		Default:            inherit,
		AutomationsDefault: inherit,
	}

	var result api.SecurityProfileSettingsResponse
	if err := r.client.Patch(ctx, orgSecurityProfileSettingsPath(state.OrgID.ValueString()), body, &result); err != nil && !IsNotFound(err) {
		resp.Diagnostics.AddError("Failed to reset security profile settings", err.Error())
	}
}

func (r *securityProfileSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("org_id"), req, resp)
}
