package provider

import (
	"context"
	"fmt"

	"github.com/cognitionai/terraform-provider-devin/internal/api"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/oapi-codegen/nullable"
)

type securityProfileNetPolicyDestinationModel struct {
	Hostname types.String `tfsdk:"hostname"`
	IPv4     types.String `tfsdk:"ipv4"`
	IPv6     types.String `tfsdk:"ipv6"`
}

type securityProfileNetPolicyModel struct {
	Allow types.List `tfsdk:"allow"`
}

type securityProfileMcpConfigModel struct {
	Servers types.Set `tfsdk:"servers"`
}

type securityProfileChannelModel struct {
	TeamID    types.String `tfsdk:"team_id"`
	ChannelID types.String `tfsdk:"channel_id"`
}

type securityProfileChannelAccessModel struct {
	Mode     types.String `tfsdk:"mode"`
	Channels types.List   `tfsdk:"channels"`
}

type securityProfileLocalHandsModel struct {
	Browser  types.Bool `tfsdk:"browser"`
	Computer types.Bool `tfsdk:"computer"`
}

var securityProfileNetPolicyDestinationAttrTypes = map[string]attr.Type{
	"hostname": types.StringType,
	"ipv4":     types.StringType,
	"ipv6":     types.StringType,
}

var securityProfileNetPolicyDestinationObjectType = types.ObjectType{
	AttrTypes: securityProfileNetPolicyDestinationAttrTypes,
}

var securityProfileNetPolicyAttrTypes = map[string]attr.Type{
	"allow": types.ListType{ElemType: securityProfileNetPolicyDestinationObjectType},
}

var securityProfileChannelAttrTypes = map[string]attr.Type{
	"team_id":    types.StringType,
	"channel_id": types.StringType,
}

var securityProfileChannelObjectType = types.ObjectType{
	AttrTypes: securityProfileChannelAttrTypes,
}

// securityProfileFields holds the attributes shared by organization-owned and
// enterprise-owned security profiles.
type securityProfileFields struct {
	ProfileID            types.String
	Name                 types.String
	NetPolicy            types.Object
	McpConfig            *securityProfileMcpConfigModel
	GitAccessLevel       types.String
	EnforcementLevel     types.String
	DevinMcpReadOnly     types.Bool
	RemoveGithubCliToken types.Bool
	LocalHands           *securityProfileLocalHandsModel
	SlackChannelAccess   *securityProfileChannelAccessModel
	SlackDmScope         types.String
	TeamsChannelAccess   *securityProfileChannelAccessModel
	TeamsDmScope         types.String
	TeamsGroupChatScope  types.String
}

type securityProfileResponseCommon struct {
	ProfileID            string
	Name                 string
	NetPolicy            nullable.Nullable[api.SecurityProfileNetPolicy]
	McpConfig            nullable.Nullable[api.SecurityProfileMcpConfig]
	GitAccessLevel       string
	EnforcementLevel     string
	DevinMcpReadOnly     bool
	RemoveGithubCliToken bool
	LocalHands           nullable.Nullable[api.SecurityProfileLocalHands]
	SlackChannelAccess   nullable.Nullable[api.SecurityProfileSlackChannelAccess]
	SlackDmScope         types.String
	TeamsChannelAccess   nullable.Nullable[api.SecurityProfileTeamsChannelAccess]
	TeamsDmScope         types.String
	TeamsGroupChatScope  types.String
}

func mapSecurityProfileCommonFields(ctx context.Context, src securityProfileResponseCommon, diags *diag.Diagnostics) securityProfileFields {
	return securityProfileFields{
		ProfileID:            types.StringValue(src.ProfileID),
		Name:                 types.StringValue(src.Name),
		NetPolicy:            mapSecurityProfileNetPolicy(ctx, src.NetPolicy, diags),
		McpConfig:            mapSecurityProfileMcpConfig(ctx, src.McpConfig, diags),
		GitAccessLevel:       types.StringValue(src.GitAccessLevel),
		EnforcementLevel:     types.StringValue(src.EnforcementLevel),
		DevinMcpReadOnly:     types.BoolValue(src.DevinMcpReadOnly),
		RemoveGithubCliToken: types.BoolValue(src.RemoveGithubCliToken),
		LocalHands:           mapLocalHands(src.LocalHands),
		SlackChannelAccess:   mapSlackChannelAccess(ctx, src.SlackChannelAccess, diags),
		SlackDmScope:         src.SlackDmScope,
		TeamsChannelAccess:   mapTeamsChannelAccess(ctx, src.TeamsChannelAccess, diags),
		TeamsDmScope:         src.TeamsDmScope,
		TeamsGroupChatScope:  src.TeamsGroupChatScope,
	}
}

func securityProfileCommonAttributes() map[string]schema.Attribute {
	emptyChannelList := types.ListValueMust(securityProfileChannelObjectType, []attr.Value{})

	return map[string]schema.Attribute{
		"profile_id": schema.StringAttribute{
			Description: "Security profile ID (assigned by Devin).",
			Computed:    true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"name": schema.StringAttribute{
			Description: "Display name of the security profile.",
			Required:    true,
		},
		"net_policy": schema.SingleNestedAttribute{
			Description: "Network egress allowlist for sessions governed by this profile. Set `allow = []` for a deny-all policy.",
			Required:    true,
			Attributes: map[string]schema.Attribute{
				"allow": schema.ListNestedAttribute{
					Description: "Allowed egress destinations; anything not listed is blocked. Each entry must set exactly one of `hostname`, `ipv4`, or `ipv6`. An empty list is a valid deny-all policy.",
					Required:    true,
					NestedObject: schema.NestedAttributeObject{
						Attributes: map[string]schema.Attribute{
							"hostname": schema.StringAttribute{
								Description: "Allowed hostname or wildcard pattern (e.g. `*.github.com`).",
								Optional:    true,
							},
							"ipv4": schema.StringAttribute{
								Description: "Allowed IPv4 address or CIDR range.",
								Optional:    true,
							},
							"ipv6": schema.StringAttribute{
								Description: "Allowed IPv6 address or CIDR range.",
								Optional:    true,
							},
						},
					},
				},
			},
		},
		"mcp_config": schema.SingleNestedAttribute{
			Description: "MCP server allowlist for sessions governed by this profile. Omit (or set to null) for no MCP opinion.",
			Optional:    true,
			Attributes: map[string]schema.Attribute{
				"servers": schema.SetAttribute{
					Description: "Allowed MCP servers keyed by canonical marketplace slug (e.g. `github`, `notion`) or custom installation slug. For marketplace-backed installations, use the canonical marketplace slug rather than a custom installation alias.",
					ElementType: types.StringType,
					Required:    true,
				},
			},
		},
		"git_access_level": schema.StringAttribute{
			Description: "Git access level for sessions governed by this profile: `read_only` or `read_write`. Defaults to `read_write`.",
			Optional:    true,
			Computed:    true,
			Default:     stringdefault.StaticString("read_write"),
			Validators: []validator.String{
				stringvalidator.OneOf("read_only", "read_write"),
			},
		},
		"enforcement_level": schema.StringAttribute{
			Description: "Enforcement level: `recommended` (can be overridden by descendant bindings) or `mandatory` (floor that descendant policies only narrow). Defaults to `recommended`.",
			Optional:    true,
			Computed:    true,
			Default:     stringdefault.StaticString("recommended"),
			Validators: []validator.String{
				stringvalidator.OneOf("recommended", "mandatory"),
			},
		},
		"devin_mcp_read_only": schema.BoolAttribute{
			Description: "When true, sessions may only call read-only Devin MCP tools. Defaults to `false`.",
			Optional:    true,
			Computed:    true,
			Default:     booldefault.StaticBool(false),
		},
		"remove_github_cli_token": schema.BoolAttribute{
			Description: "When true, the GitHub CLI token is removed from the session machine, preventing direct GitHub API access. Defaults to `true`.",
			Optional:    true,
			Computed:    true,
			Default:     booldefault.StaticBool(true),
		},
		"local_hands": schema.SingleNestedAttribute{
			Description: "Local Hands for sessions under this profile. Omit (or set to null) to turn Local Hands off. When set, sessions may run commands and read and write files on a user's machine, plus the tools set to `true` in the object. Local Hands can reach network destinations that this profile does not allow.",
			Optional:    true,
			Attributes: map[string]schema.Attribute{
				"browser": schema.BoolAttribute{
					Description: "When true, sessions may control the user's browser through Local Hands. The browser acts on each site where the user is signed in. Defaults to `false`.",
					Optional:    true,
					Computed:    true,
					Default:     booldefault.StaticBool(false),
				},
				"computer": schema.BoolAttribute{
					Description: "When true, sessions may control the desktop of the user's machine through Local Hands. Defaults to `false`.",
					Optional:    true,
					Computed:    true,
					Default:     booldefault.StaticBool(false),
				},
			},
		},
		"slack_channel_access": schema.SingleNestedAttribute{
			Description: "Ceiling on the Slack channels sessions governed by this profile may read and post in. Omit (or set to null) for no opinion.",
			Optional:    true,
			Attributes: map[string]schema.Attribute{
				"mode": schema.StringAttribute{
					Description: "Slack channel access mode: `none`, `specific`, or `all_public`.",
					Required:    true,
					Validators: []validator.String{
						stringvalidator.OneOf("none", "specific", "all_public"),
					},
				},
				"channels": schema.ListNestedAttribute{
					Description: "Channels allowed when `mode` is `specific`; must be omitted or empty for other modes.",
					Optional:    true,
					Computed:    true,
					Default:     listdefault.StaticValue(emptyChannelList),
					NestedObject: schema.NestedAttributeObject{
						Attributes: map[string]schema.Attribute{
							"team_id": schema.StringAttribute{
								Description: "Slack workspace (team) ID.",
								Required:    true,
							},
							"channel_id": schema.StringAttribute{
								Description: "Slack channel ID.",
								Required:    true,
							},
						},
					},
				},
			},
		},
		"slack_dm_scope": schema.StringAttribute{
			Description: "Ceiling on who may DM Devin in Slack under this profile: `disabled`, `org_members`, or `workspace`. Omit (or set to null) for no opinion.",
			Optional:    true,
			Validators: []validator.String{
				stringvalidator.OneOf("disabled", "org_members", "workspace"),
			},
		},
		"teams_channel_access": schema.SingleNestedAttribute{
			Description: "Ceiling on the Microsoft Teams channels sessions governed by this profile may read and post in. Omit (or set to null) for no opinion.",
			Optional:    true,
			Attributes: map[string]schema.Attribute{
				"mode": schema.StringAttribute{
					Description: "Teams channel access mode: `none`, `specific`, or `installed_teams`.",
					Required:    true,
					Validators: []validator.String{
						stringvalidator.OneOf("none", "specific", "installed_teams"),
					},
				},
				"channels": schema.ListNestedAttribute{
					Description: "Channels allowed when `mode` is `specific`; must be omitted or empty for other modes.",
					Optional:    true,
					Computed:    true,
					Default:     listdefault.StaticValue(emptyChannelList),
					NestedObject: schema.NestedAttributeObject{
						Attributes: map[string]schema.Attribute{
							"team_id": schema.StringAttribute{
								Description: "Microsoft Teams team ID.",
								Required:    true,
							},
							"channel_id": schema.StringAttribute{
								Description: "Microsoft Teams channel ID.",
								Required:    true,
							},
						},
					},
				},
			},
		},
		"teams_dm_scope": schema.StringAttribute{
			Description: "Ceiling on who may DM Devin in Microsoft Teams under this profile: `disabled` or `installed_users`. Omit (or set to null) for no opinion.",
			Optional:    true,
			Validators: []validator.String{
				stringvalidator.OneOf("disabled", "installed_users"),
			},
		},
		"teams_group_chat_scope": schema.StringAttribute{
			Description: "Ceiling on who may message Devin in Microsoft Teams group chats under this profile: `disabled` or `origin_chat`. Omit (or set to null) for no opinion.",
			Optional:    true,
			Validators: []validator.String{
				stringvalidator.OneOf("disabled", "origin_chat"),
			},
		},
	}
}

func validateSecurityProfileNetPolicy(ctx context.Context, npObj types.Object, diags *diag.Diagnostics) {
	if npObj.IsNull() || npObj.IsUnknown() {
		return
	}
	var np securityProfileNetPolicyModel
	diags.Append(npObj.As(ctx, &np, basetypes.ObjectAsOptions{})...)
	if diags.HasError() || np.Allow.IsNull() || np.Allow.IsUnknown() {
		return
	}
	var allow []securityProfileNetPolicyDestinationModel
	diags.Append(np.Allow.ElementsAs(ctx, &allow, false)...)
	if diags.HasError() {
		return
	}
	for i, dest := range allow {
		if dest.Hostname.IsUnknown() || dest.IPv4.IsUnknown() || dest.IPv6.IsUnknown() {
			continue
		}
		setCount := 0
		if !dest.Hostname.IsNull() {
			setCount++
		}
		if !dest.IPv4.IsNull() {
			setCount++
		}
		if !dest.IPv6.IsNull() {
			setCount++
		}
		if setCount != 1 {
			diags.AddAttributeError(
				path.Root("net_policy").AtName("allow").AtListIndex(i),
				"Invalid network policy destination",
				"Each net_policy.allow entry must specify exactly one of hostname, ipv4, or ipv6.",
			)
		}
	}
}

func validateSecurityProfileChannelAccess(attrPath path.Path, m *securityProfileChannelAccessModel, diags *diag.Diagnostics) {
	if m == nil || m.Mode.IsUnknown() || m.Mode.IsNull() || m.Channels.IsNull() || m.Channels.IsUnknown() {
		return
	}
	if m.Mode.ValueString() != "specific" && len(m.Channels.Elements()) > 0 {
		diags.AddAttributeError(
			attrPath.AtName("channels"),
			"Unexpected channels",
			"channels must be omitted or empty unless mode is \"specific\".",
		)
	}
}

func validateDefaultBinding(attrPath path.Path, selection, profileID types.String, diags *diag.Diagnostics) {
	if selection.IsUnknown() || selection.IsNull() || profileID.IsUnknown() {
		return
	}
	sel := selection.ValueString()
	hasProfileID := !profileID.IsNull() && profileID.ValueString() != ""
	if sel == "profile" && !hasProfileID {
		diags.AddAttributeError(
			attrPath.AtName("profile_id"),
			"Missing profile_id",
			"profile_id is required when selection is \"profile\".",
		)
	}
	if sel != "profile" && !profileID.IsNull() {
		diags.AddAttributeError(
			attrPath.AtName("profile_id"),
			"Unexpected profile_id",
			"profile_id must be omitted unless selection is \"profile\".",
		)
	}
}

func buildSecurityProfileNetPolicy(ctx context.Context, npObj types.Object, diags *diag.Diagnostics) nullable.Nullable[api.SecurityProfileNetPolicy] {
	// Omit net_policy when unset/unknown so Create gets the API's restrictive
	// git-host-only default and Update preserves any existing allowlist rather
	// than failing open with explicit null.
	if npObj.IsNull() || npObj.IsUnknown() {
		return nullable.Nullable[api.SecurityProfileNetPolicy]{}
	}
	var np securityProfileNetPolicyModel
	diags.Append(npObj.As(ctx, &np, basetypes.ObjectAsOptions{})...)
	if diags.HasError() || np.Allow.IsNull() || np.Allow.IsUnknown() {
		return nullable.Nullable[api.SecurityProfileNetPolicy]{}
	}
	var allow []securityProfileNetPolicyDestinationModel
	diags.Append(np.Allow.ElementsAs(ctx, &allow, false)...)
	if diags.HasError() {
		return nullable.Nullable[api.SecurityProfileNetPolicy]{}
	}
	items := make([]api.SecurityProfileNetPolicy_Allow_Item, 0, len(allow))
	for i, dest := range allow {
		var item api.SecurityProfileNetPolicy_Allow_Item
		var err error
		switch {
		case !dest.Hostname.IsNull() && !dest.Hostname.IsUnknown():
			err = item.FromSecurityProfileHostnameDestination(api.SecurityProfileHostnameDestination{
				Hostname: dest.Hostname.ValueString(),
			})
		case !dest.IPv4.IsNull() && !dest.IPv4.IsUnknown():
			err = item.FromSecurityProfileIpv4Destination(api.SecurityProfileIpv4Destination{
				Ipv4: dest.IPv4.ValueString(),
			})
		case !dest.IPv6.IsNull() && !dest.IPv6.IsUnknown():
			err = item.FromSecurityProfileIpv6Destination(api.SecurityProfileIpv6Destination{
				Ipv6: dest.IPv6.ValueString(),
			})
		default:
			diags.AddAttributeError(
				path.Root("net_policy").AtName("allow").AtListIndex(i),
				"Invalid network policy destination",
				"Each net_policy.allow entry must specify exactly one of hostname, ipv4, or ipv6.",
			)
			continue
		}
		if err != nil {
			diags.AddAttributeError(
				path.Root("net_policy").AtName("allow").AtListIndex(i),
				"Failed to encode network policy destination",
				err.Error(),
			)
			continue
		}
		items = append(items, item)
	}
	return nullable.NewNullableWithValue(api.SecurityProfileNetPolicy{Allow: items})
}

func mapSecurityProfileNetPolicy(ctx context.Context, v nullable.Nullable[api.SecurityProfileNetPolicy], diags *diag.Diagnostics) types.Object {
	if !v.IsSpecified() || v.IsNull() {
		return types.ObjectNull(securityProfileNetPolicyAttrTypes)
	}
	np := v.MustGet()
	allow := make([]securityProfileNetPolicyDestinationModel, 0, len(np.Allow))
	for i, item := range np.Allow {
		dest := securityProfileNetPolicyDestinationModel{
			Hostname: types.StringNull(),
			IPv4:     types.StringNull(),
			IPv6:     types.StringNull(),
		}
		if h, err := item.AsSecurityProfileHostnameDestination(); err == nil && h.Hostname != "" {
			dest.Hostname = types.StringValue(h.Hostname)
		} else if v4, err := item.AsSecurityProfileIpv4Destination(); err == nil && v4.Ipv4 != "" {
			dest.IPv4 = types.StringValue(v4.Ipv4)
		} else if v6, err := item.AsSecurityProfileIpv6Destination(); err == nil && v6.Ipv6 != "" {
			dest.IPv6 = types.StringValue(v6.Ipv6)
		} else {
			diags.AddError(
				"Unexpected network policy destination",
				fmt.Sprintf("API returned an unrecognized net_policy.allow entry at index %d.", i),
			)
			continue
		}
		allow = append(allow, dest)
	}
	allowList, d := types.ListValueFrom(ctx, securityProfileNetPolicyDestinationObjectType, allow)
	diags.Append(d...)
	obj, d := types.ObjectValueFrom(ctx, securityProfileNetPolicyAttrTypes, securityProfileNetPolicyModel{
		Allow: allowList,
	})
	diags.Append(d...)
	return obj
}

func buildSecurityProfileMcpConfig(ctx context.Context, m *securityProfileMcpConfigModel, diags *diag.Diagnostics) nullable.Nullable[api.SecurityProfileMcpConfig] {
	if m == nil {
		return nullable.NewNullNullable[api.SecurityProfileMcpConfig]()
	}
	servers := []string{}
	if !m.Servers.IsNull() && !m.Servers.IsUnknown() {
		diags.Append(m.Servers.ElementsAs(ctx, &servers, false)...)
	}
	return nullable.NewNullableWithValue(api.SecurityProfileMcpConfig{Servers: servers})
}

func mapSecurityProfileMcpConfig(ctx context.Context, v nullable.Nullable[api.SecurityProfileMcpConfig], diags *diag.Diagnostics) *securityProfileMcpConfigModel {
	if !v.IsSpecified() || v.IsNull() {
		return nil
	}
	mc := v.MustGet()
	servers := mc.Servers
	if servers == nil {
		servers = []string{}
	}
	setVal, d := types.SetValueFrom(ctx, types.StringType, servers)
	diags.Append(d...)
	return &securityProfileMcpConfigModel{Servers: setVal}
}

func extractChannels(ctx context.Context, list types.List, diags *diag.Diagnostics) []securityProfileChannelModel {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	var channels []securityProfileChannelModel
	diags.Append(list.ElementsAs(ctx, &channels, false)...)
	return channels
}

func buildLocalHands(m *securityProfileLocalHandsModel) nullable.Nullable[api.SecurityProfileLocalHands] {
	if m == nil {
		return nullable.NewNullNullable[api.SecurityProfileLocalHands]()
	}
	browser := m.Browser.ValueBool()
	computer := m.Computer.ValueBool()
	return nullable.NewNullableWithValue(api.SecurityProfileLocalHands{
		Browser:  &browser,
		Computer: &computer,
	})
}

func mapLocalHands(v nullable.Nullable[api.SecurityProfileLocalHands]) *securityProfileLocalHandsModel {
	if !v.IsSpecified() || v.IsNull() {
		return nil
	}
	s := v.MustGet()
	return &securityProfileLocalHandsModel{
		Browser:  types.BoolValue(s.Browser != nil && *s.Browser),
		Computer: types.BoolValue(s.Computer != nil && *s.Computer),
	}
}

func buildSlackChannelAccess(ctx context.Context, m *securityProfileChannelAccessModel, diags *diag.Diagnostics) nullable.Nullable[api.SecurityProfileSlackChannelAccess] {
	if m == nil {
		return nullable.NewNullNullable[api.SecurityProfileSlackChannelAccess]()
	}
	raw := extractChannels(ctx, m.Channels, diags)
	channels := make([]api.SecurityProfileSlackChannel, 0, len(raw))
	for _, ch := range raw {
		channels = append(channels, api.SecurityProfileSlackChannel{
			TeamID:    ch.TeamID.ValueString(),
			ChannelID: ch.ChannelID.ValueString(),
		})
	}
	return nullable.NewNullableWithValue(api.SecurityProfileSlackChannelAccess{
		Mode:     api.SecurityProfileSlackChannelAccessMode(m.Mode.ValueString()),
		Channels: &channels,
	})
}

func mapSlackChannelAccess(ctx context.Context, v nullable.Nullable[api.SecurityProfileSlackChannelAccess], diags *diag.Diagnostics) *securityProfileChannelAccessModel {
	if !v.IsSpecified() || v.IsNull() {
		return nil
	}
	s := v.MustGet()
	channels := []securityProfileChannelModel{}
	if s.Channels != nil {
		for _, ch := range *s.Channels {
			channels = append(channels, securityProfileChannelModel{
				TeamID:    types.StringValue(ch.TeamID),
				ChannelID: types.StringValue(ch.ChannelID),
			})
		}
	}
	listVal, d := types.ListValueFrom(ctx, securityProfileChannelObjectType, channels)
	diags.Append(d...)
	return &securityProfileChannelAccessModel{
		Mode:     types.StringValue(string(s.Mode)),
		Channels: listVal,
	}
}

func buildTeamsChannelAccess(ctx context.Context, m *securityProfileChannelAccessModel, diags *diag.Diagnostics) nullable.Nullable[api.SecurityProfileTeamsChannelAccess] {
	if m == nil {
		return nullable.NewNullNullable[api.SecurityProfileTeamsChannelAccess]()
	}
	raw := extractChannels(ctx, m.Channels, diags)
	channels := make([]api.SecurityProfileTeamsChannel, 0, len(raw))
	for _, ch := range raw {
		channels = append(channels, api.SecurityProfileTeamsChannel{
			TeamID:    ch.TeamID.ValueString(),
			ChannelID: ch.ChannelID.ValueString(),
		})
	}
	return nullable.NewNullableWithValue(api.SecurityProfileTeamsChannelAccess{
		Mode:     api.SecurityProfileTeamsChannelAccessMode(m.Mode.ValueString()),
		Channels: &channels,
	})
}

func mapTeamsChannelAccess(ctx context.Context, v nullable.Nullable[api.SecurityProfileTeamsChannelAccess], diags *diag.Diagnostics) *securityProfileChannelAccessModel {
	if !v.IsSpecified() || v.IsNull() {
		return nil
	}
	s := v.MustGet()
	channels := []securityProfileChannelModel{}
	if s.Channels != nil {
		for _, ch := range *s.Channels {
			channels = append(channels, securityProfileChannelModel{
				TeamID:    types.StringValue(ch.TeamID),
				ChannelID: types.StringValue(ch.ChannelID),
			})
		}
	}
	listVal, d := types.ListValueFrom(ctx, securityProfileChannelObjectType, channels)
	diags.Append(d...)
	return &securityProfileChannelAccessModel{
		Mode:     types.StringValue(string(s.Mode)),
		Channels: listVal,
	}
}

func nullableEnumFrom[T ~string](value types.String) nullable.Nullable[T] {
	if value.IsNull() || value.IsUnknown() {
		return nullable.NewNullNullable[T]()
	}
	return nullable.NewNullableWithValue(T(value.ValueString()))
}

func stringFromNullableEnum[T ~string](value nullable.Nullable[T]) types.String {
	if !value.IsSpecified() || value.IsNull() {
		return types.StringNull()
	}
	return types.StringValue(string(value.MustGet()))
}

func buildSecurityProfileCreateRequest(ctx context.Context, f securityProfileFields, diags *diag.Diagnostics) api.SecurityProfileCreateRequest {
	gitAccess := api.SecurityProfileCreateRequestGitAccessLevel(f.GitAccessLevel.ValueString())
	enforcement := api.SecurityProfileCreateRequestEnforcementLevel(f.EnforcementLevel.ValueString())
	devinMcpReadOnly := f.DevinMcpReadOnly.ValueBool()
	removeGithubCliToken := f.RemoveGithubCliToken.ValueBool()

	return api.SecurityProfileCreateRequest{
		Name:                 f.Name.ValueString(),
		NetPolicy:            buildSecurityProfileNetPolicy(ctx, f.NetPolicy, diags),
		McpConfig:            buildSecurityProfileMcpConfig(ctx, f.McpConfig, diags),
		GitAccessLevel:       &gitAccess,
		EnforcementLevel:     &enforcement,
		DevinMcpReadOnly:     &devinMcpReadOnly,
		RemoveGithubCliToken: &removeGithubCliToken,
		LocalHands:           buildLocalHands(f.LocalHands),
		SlackChannelAccess:   buildSlackChannelAccess(ctx, f.SlackChannelAccess, diags),
		SlackDmScope:         nullableEnumFrom[api.SecurityProfileCreateRequestSlackDmScope](f.SlackDmScope),
		TeamsChannelAccess:   buildTeamsChannelAccess(ctx, f.TeamsChannelAccess, diags),
		TeamsDmScope:         nullableEnumFrom[api.SecurityProfileCreateRequestTeamsDmScope](f.TeamsDmScope),
		TeamsGroupChatScope:  nullableEnumFrom[api.SecurityProfileCreateRequestTeamsGroupChatScope](f.TeamsGroupChatScope),
	}
}

func buildSecurityProfileUpdateRequest(ctx context.Context, f securityProfileFields, diags *diag.Diagnostics) api.SecurityProfileUpdateRequest {
	return api.SecurityProfileUpdateRequest{
		Name:                 nullable.NewNullableWithValue(f.Name.ValueString()),
		NetPolicy:            buildSecurityProfileNetPolicy(ctx, f.NetPolicy, diags),
		McpConfig:            buildSecurityProfileMcpConfig(ctx, f.McpConfig, diags),
		GitAccessLevel:       nullable.NewNullableWithValue(api.SecurityProfileUpdateRequestGitAccessLevel(f.GitAccessLevel.ValueString())),
		EnforcementLevel:     nullable.NewNullableWithValue(api.SecurityProfileUpdateRequestEnforcementLevel(f.EnforcementLevel.ValueString())),
		DevinMcpReadOnly:     nullable.NewNullableWithValue(f.DevinMcpReadOnly.ValueBool()),
		RemoveGithubCliToken: nullable.NewNullableWithValue(f.RemoveGithubCliToken.ValueBool()),
		LocalHands:           buildLocalHands(f.LocalHands),
		SlackChannelAccess:   buildSlackChannelAccess(ctx, f.SlackChannelAccess, diags),
		SlackDmScope:         nullableEnumFrom[api.SecurityProfileUpdateRequestSlackDmScope](f.SlackDmScope),
		TeamsChannelAccess:   buildTeamsChannelAccess(ctx, f.TeamsChannelAccess, diags),
		TeamsDmScope:         nullableEnumFrom[api.SecurityProfileUpdateRequestTeamsDmScope](f.TeamsDmScope),
		TeamsGroupChatScope:  nullableEnumFrom[api.SecurityProfileUpdateRequestTeamsGroupChatScope](f.TeamsGroupChatScope),
	}
}
