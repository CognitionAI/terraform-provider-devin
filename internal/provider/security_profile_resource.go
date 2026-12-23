package provider

import (
	"context"

	"github.com/cognitionai/terraform-provider-devin/internal/api"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &securityProfileResource{}
var _ resource.ResourceWithImportState = &securityProfileResource{}
var _ resource.ResourceWithIdentity = &securityProfileResource{}
var _ resource.ResourceWithValidateConfig = &securityProfileResource{}

type securityProfileResource struct {
	client *Client
}

type securityProfileModel struct {
	ProfileID            types.String                       `tfsdk:"profile_id"`
	OrgID                types.String                       `tfsdk:"org_id"`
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

func (m *securityProfileModel) toFields() securityProfileFields {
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

func NewSecurityProfileResource() resource.Resource {
	return &securityProfileResource{}
}

func (r *securityProfileResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_security_profile"
}

func (r *securityProfileResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := securityProfileCommonAttributes()
	attrs["org_id"] = schema.StringAttribute{
		Description: "Organization ID that owns this security profile.",
		Required:    true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.RequiresReplace(),
		},
	}
	resp.Schema = schema.Schema{
		Description: "Manages an organization-owned security profile (network egress allowlist, MCP server allowlist, " +
			"git access level, and Slack/Teams ceilings). Use `devin_enterprise_security_profile` for enterprise-wide " +
			"profiles shared across organizations.",
		Attributes: attrs,
	}
}

func (r *securityProfileResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = securityProfileIdentitySchema()
}

func (r *securityProfileResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.client = req.ProviderData.(*Client)
}

func (r *securityProfileResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config securityProfileModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	validateSecurityProfileNetPolicy(ctx, config.NetPolicy, &resp.Diagnostics)
	validateSecurityProfileChannelAccess(path.Root("slack_channel_access"), config.SlackChannelAccess, &resp.Diagnostics)
	validateSecurityProfileChannelAccess(path.Root("teams_channel_access"), config.TeamsChannelAccess, &resp.Diagnostics)
}

func (r *securityProfileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan securityProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := buildSecurityProfileCreateRequest(ctx, plan.toFields(), &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	var result api.SecurityProfileResponse
	if err := r.client.Post(ctx, orgSecurityProfilesPath(plan.OrgID.ValueString()), body, &result); err != nil {
		resp.Diagnostics.AddError("Failed to create security profile", err.Error())
		return
	}

	mapOrgSecurityProfileResponseToModel(ctx, &result, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	setIdentity(ctx, resp.Identity, securityProfileIdentityModel{OrgID: plan.OrgID, ProfileID: plan.ProfileID}, &resp.Diagnostics)
}

func (r *securityProfileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state securityProfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var result api.SecurityProfileResponse
	err := r.client.Get(ctx, orgSecurityProfilePath(state.OrgID.ValueString(), state.ProfileID.ValueString()), &result)
	if IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Failed to read security profile", err.Error())
		return
	}

	mapOrgSecurityProfileResponseToModel(ctx, &result, &state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	setIdentity(ctx, resp.Identity, securityProfileIdentityModel{OrgID: state.OrgID, ProfileID: state.ProfileID}, &resp.Diagnostics)
}

func (r *securityProfileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state securityProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := buildSecurityProfileUpdateRequest(ctx, plan.toFields(), &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	var result api.SecurityProfileResponse
	if err := r.client.Patch(ctx, orgSecurityProfilePath(state.OrgID.ValueString(), state.ProfileID.ValueString()), body, &result); err != nil {
		resp.Diagnostics.AddError("Failed to update security profile", err.Error())
		return
	}

	mapOrgSecurityProfileResponseToModel(ctx, &result, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	setIdentity(ctx, resp.Identity, securityProfileIdentityModel{OrgID: plan.OrgID, ProfileID: plan.ProfileID}, &resp.Diagnostics)
}

func (r *securityProfileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state securityProfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.Delete(ctx, orgSecurityProfilePath(state.OrgID.ValueString(), state.ProfileID.ValueString()), nil); err != nil && !IsNotFound(err) {
		resp.Diagnostics.AddError("Failed to delete security profile", err.Error())
	}
}

func (r *securityProfileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importComposite(ctx, req, resp, "org_id", "profile_id")
}

func (m *securityProfileModel) applyFields(f securityProfileFields) {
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

func mapOrgSecurityProfileResponseToModel(ctx context.Context, result *api.SecurityProfileResponse, model *securityProfileModel, diags *diag.Diagnostics) {
	model.OrgID = types.StringValue(result.OrgID)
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
