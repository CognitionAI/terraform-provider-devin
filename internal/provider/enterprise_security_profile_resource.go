package provider

import (
	"context"

	"github.com/cognitionai/terraform-provider-devin/internal/api"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &enterpriseSecurityProfileResource{}
var _ resource.ResourceWithImportState = &enterpriseSecurityProfileResource{}
var _ resource.ResourceWithIdentity = &enterpriseSecurityProfileResource{}
var _ resource.ResourceWithValidateConfig = &enterpriseSecurityProfileResource{}

type enterpriseSecurityProfileResource struct {
	client *Client
}

type enterpriseSecurityProfileModel struct {
	ProfileID            types.String                       `tfsdk:"profile_id"`
	Name                 types.String                       `tfsdk:"name"`
	NetPolicy            types.Object                       `tfsdk:"net_policy"`
	McpConfig            *securityProfileMcpConfigModel     `tfsdk:"mcp_config"`
	GitAccessLevel       types.String                       `tfsdk:"git_access_level"`
	EnforcementLevel     types.String                       `tfsdk:"enforcement_level"`
	DevinMcpReadOnly     types.Bool                         `tfsdk:"devin_mcp_read_only"`
	RemoveGithubCliToken types.Bool                         `tfsdk:"remove_github_cli_token"`
	LocalHands           *securityProfileLocalHandsModel    `tfsdk:"local_hands"`
	SlackChannelAccess   *securityProfileChannelAccessModel `tfsdk:"slack_channel_access"`
	SlackDmScope         types.String                       `tfsdk:"slack_dm_scope"`
	TeamsChannelAccess   *securityProfileChannelAccessModel `tfsdk:"teams_channel_access"`
	TeamsDmScope         types.String                       `tfsdk:"teams_dm_scope"`
	TeamsGroupChatScope  types.String                       `tfsdk:"teams_group_chat_scope"`
}

func (m *enterpriseSecurityProfileModel) toFields() securityProfileFields {
	return securityProfileFields{
		ProfileID:            m.ProfileID,
		Name:                 m.Name,
		NetPolicy:            m.NetPolicy,
		McpConfig:            m.McpConfig,
		GitAccessLevel:       m.GitAccessLevel,
		EnforcementLevel:     m.EnforcementLevel,
		DevinMcpReadOnly:     m.DevinMcpReadOnly,
		RemoveGithubCliToken: m.RemoveGithubCliToken,
		LocalHands:           m.LocalHands,
		SlackChannelAccess:   m.SlackChannelAccess,
		SlackDmScope:         m.SlackDmScope,
		TeamsChannelAccess:   m.TeamsChannelAccess,
		TeamsDmScope:         m.TeamsDmScope,
		TeamsGroupChatScope:  m.TeamsGroupChatScope,
	}
}

func NewEnterpriseSecurityProfileResource() resource.Resource {
	return &enterpriseSecurityProfileResource{}
}

func (r *enterpriseSecurityProfileResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_enterprise_security_profile"
}

func (r *enterpriseSecurityProfileResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an enterprise-owned security profile shared across all organizations in the enterprise " +
			"(network egress allowlist, MCP server allowlist, git access level, and Slack/Teams ceilings). " +
			"Use `devin_security_profile` for organization-scoped profiles.",
		Attributes: securityProfileCommonAttributes(),
	}
}

func (r *enterpriseSecurityProfileResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = enterpriseSecurityProfileIdentitySchema()
}

func (r *enterpriseSecurityProfileResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.client = req.ProviderData.(*Client)
}

func (r *enterpriseSecurityProfileResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config enterpriseSecurityProfileModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	validateSecurityProfileNetPolicy(ctx, config.NetPolicy, &resp.Diagnostics)
	validateSecurityProfileChannelAccess(path.Root("slack_channel_access"), config.SlackChannelAccess, &resp.Diagnostics)
	validateSecurityProfileChannelAccess(path.Root("teams_channel_access"), config.TeamsChannelAccess, &resp.Diagnostics)
}

func (r *enterpriseSecurityProfileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan enterpriseSecurityProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := buildSecurityProfileCreateRequest(ctx, plan.toFields(), &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	var result api.EnterpriseSecurityProfileResponse
	if err := r.client.Post(ctx, enterpriseSecurityProfilesPath, body, &result); err != nil {
		resp.Diagnostics.AddError("Failed to create enterprise security profile", err.Error())
		return
	}

	mapEnterpriseSecurityProfileResponseToModel(ctx, &result, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	setIdentity(ctx, resp.Identity, enterpriseSecurityProfileIdentityModel{ProfileID: plan.ProfileID}, &resp.Diagnostics)
}

func (r *enterpriseSecurityProfileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state enterpriseSecurityProfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var result api.EnterpriseSecurityProfileResponse
	err := r.client.Get(ctx, enterpriseSecurityProfilePath(state.ProfileID.ValueString()), &result)
	if IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Failed to read enterprise security profile", err.Error())
		return
	}

	mapEnterpriseSecurityProfileResponseToModel(ctx, &result, &state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	setIdentity(ctx, resp.Identity, enterpriseSecurityProfileIdentityModel{ProfileID: state.ProfileID}, &resp.Diagnostics)
}

func (r *enterpriseSecurityProfileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state enterpriseSecurityProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := buildSecurityProfileUpdateRequest(ctx, plan.toFields(), &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	var result api.EnterpriseSecurityProfileResponse
	if err := r.client.Patch(ctx, enterpriseSecurityProfilePath(state.ProfileID.ValueString()), body, &result); err != nil {
		resp.Diagnostics.AddError("Failed to update enterprise security profile", err.Error())
		return
	}

	mapEnterpriseSecurityProfileResponseToModel(ctx, &result, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	setIdentity(ctx, resp.Identity, enterpriseSecurityProfileIdentityModel{ProfileID: plan.ProfileID}, &resp.Diagnostics)
}

func (r *enterpriseSecurityProfileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state enterpriseSecurityProfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.Delete(ctx, enterpriseSecurityProfilePath(state.ProfileID.ValueString()), nil); err != nil && !IsNotFound(err) {
		resp.Diagnostics.AddError("Failed to delete enterprise security profile", err.Error())
	}
}

func (r *enterpriseSecurityProfileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughWithIdentity(ctx, path.Root("profile_id"), path.Root("profile_id"), req, resp)
}

func (m *enterpriseSecurityProfileModel) applyFields(f securityProfileFields) {
	m.ProfileID = f.ProfileID
	m.Name = f.Name
	m.NetPolicy = f.NetPolicy
	m.McpConfig = f.McpConfig
	m.GitAccessLevel = f.GitAccessLevel
	m.EnforcementLevel = f.EnforcementLevel
	m.DevinMcpReadOnly = f.DevinMcpReadOnly
	m.RemoveGithubCliToken = f.RemoveGithubCliToken
	m.LocalHands = f.LocalHands
	m.SlackChannelAccess = f.SlackChannelAccess
	m.SlackDmScope = f.SlackDmScope
	m.TeamsChannelAccess = f.TeamsChannelAccess
	m.TeamsDmScope = f.TeamsDmScope
	m.TeamsGroupChatScope = f.TeamsGroupChatScope
}

func mapEnterpriseSecurityProfileResponseToModel(ctx context.Context, result *api.EnterpriseSecurityProfileResponse, model *enterpriseSecurityProfileModel, diags *diag.Diagnostics) {
	model.applyFields(mapSecurityProfileCommonFields(ctx, securityProfileResponseCommon{
		ProfileID:            result.ProfileID,
		Name:                 result.Name,
		NetPolicy:            result.NetPolicy,
		McpConfig:            result.McpConfig,
		GitAccessLevel:       string(result.GitAccessLevel),
		EnforcementLevel:     string(result.EnforcementLevel),
		DevinMcpReadOnly:     result.DevinMcpReadOnly,
		RemoveGithubCliToken: result.RemoveGithubCliToken,
		LocalHands:           result.LocalHands,
		SlackChannelAccess:   result.SlackChannelAccess,
		SlackDmScope:         stringFromNullableEnum(result.SlackDmScope),
		TeamsChannelAccess:   result.TeamsChannelAccess,
		TeamsDmScope:         stringFromNullableEnum(result.TeamsDmScope),
		TeamsGroupChatScope:  stringFromNullableEnum(result.TeamsGroupChatScope),
	}, diags))
}
