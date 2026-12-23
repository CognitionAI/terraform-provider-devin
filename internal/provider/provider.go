package provider

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = &DevinProvider{}
var _ provider.ProviderWithListResources = &DevinProvider{}

type DevinProvider struct {
	version string
}

type DevinProviderModel struct {
	APIUrl types.String `tfsdk:"api_url"`
	Token  types.String `tfsdk:"token"`

	ServiceUserID types.String `tfsdk:"service_user_id"`
	OIDCToken     types.String `tfsdk:"oidc_token"`

	PlanServiceUserID types.String `tfsdk:"plan_service_user_id"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &DevinProvider{version: version}
	}
}

func (p *DevinProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "devin"
	resp.Version = p.version
}

func (p *DevinProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage Devin resources via the v3 API. Authenticates as an enterprise or organization service user, with its token or with an OIDC workload identity token.",
		Attributes: map[string]schema.Attribute{
			"api_url": schema.StringAttribute{
				Description: "Devin API base URL. Defaults to DEVIN_API_URL env var, or https://api.devin.ai.",
				Optional:    true,
			},
			"token": schema.StringAttribute{
				Description: "Service user token (cog_ prefix). Defaults to DEVIN_TOKEN env var.",
				Optional:    true,
				Sensitive:   true,
			},
			"service_user_id": schema.StringAttribute{
				Description: "ID of the service user to sign in as with OIDC. Setting it selects OIDC: the provider exchanges the workload identity token for a short-lived token of this service user, which must have a federated credential matching the workload. Conflicts with token. Defaults to DEVIN_SERVICE_USER_ID env var.",
				Optional:    true,
			},
			"plan_service_user_id": schema.StringAttribute{
				Description: "ID of the service user to sign in as with OIDC during the plan phase of an HCP Terraform or Terraform Enterprise run, to give plans a service user with fewer permissions than applies. Requires service_user_id, which is used for applies and everything else. The provider uses this ID when the terraform_run_phase claim of the workload identity token is plan. Defaults to DEVIN_PLAN_SERVICE_USER_ID env var.",
				Optional:    true,
			},
			"oidc_token": schema.StringAttribute{
				Description: "OIDC workload identity token (JWT) to exchange. Defaults to DEVIN_OIDC_TOKEN env var, then TFC_WORKLOAD_IDENTITY_TOKEN_DEVIN, which HCP Terraform and Terraform Enterprise set for each run of a workspace that has TFC_WORKLOAD_IDENTITY_AUDIENCE_DEVIN.",
				Optional:    true,
				Sensitive:   true,
			},
		},
	}
}

func (p *DevinProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config DevinProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.APIUrl.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("api_url"), "Unknown api_url",
			"The provider api_url is derived from a value that is not known until apply. Use a static value or the DEVIN_API_URL environment variable.")
	}
	if config.Token.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("token"), "Unknown token",
			"The provider token is derived from a value that is not known until apply. Use a static value or the DEVIN_TOKEN environment variable.")
	}
	if resp.Diagnostics.HasError() {
		return
	}

	apiURL := envOrDefault(config.APIUrl, "DEVIN_API_URL", "https://api.devin.ai")
	token := envOrDefault(config.Token, "DEVIN_TOKEN", "")

	if parsed, err := url.Parse(apiURL); err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		resp.Diagnostics.AddAttributeError(path.Root("api_url"), "Invalid api_url",
			fmt.Sprintf("The api_url %q is not a valid http(s) URL.", apiURL))
		return
	}

	// An unknown value would read as unset and silently select another
	// credential, so the provider would act as a different identity.
	for name, attr := range map[string]types.String{
		"service_user_id":      config.ServiceUserID,
		"plan_service_user_id": config.PlanServiceUserID,
		"oidc_token":           config.OIDCToken,
	} {
		if attr.IsUnknown() {
			resp.Diagnostics.AddAttributeError(path.Root(name), "Unknown "+name,
				fmt.Sprintf("The %s attribute is not known until apply, so the provider cannot tell which credentials to sign in with. Set it to a value known at plan time, or use its environment variable.", name))
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	userAgent := UserAgent(req.TerraformVersion, p.version)
	client := &Client{
		BaseURL:            apiURL,
		Token:              token,
		UserAgent:          userAgent,
		HTTPClient:         NewRetryHTTPClient(),
		MutatingHTTPClient: NewMutatingRetryHTTPClient(),
	}

	serviceUserID := envOrDefault(config.ServiceUserID, "DEVIN_SERVICE_USER_ID", "")
	planServiceUserID := envOrDefault(config.PlanServiceUserID, "DEVIN_PLAN_SERVICE_USER_ID", "")

	if serviceUserID != "" || planServiceUserID != "" {
		if token != "" {
			resp.Diagnostics.AddError("Conflicting credentials",
				"Both a token and a service user ID are set. Set token (or DEVIN_TOKEN) to sign in with a stored token, or service_user_id (or DEVIN_SERVICE_USER_ID) to sign in with OIDC, not both.")
			return
		}
		if serviceUserID == "" {
			resp.Diagnostics.AddError("Missing service user ID",
				"plan_service_user_id is set without service_user_id. Set service_user_id (or DEVIN_SERVICE_USER_ID) to the service user for applies; plan_service_user_id only replaces it during a plan.")
			return
		}
		// Only the token HCP Terraform and Terraform Enterprise issue for the
		// DEVIN audience tag is read: the untagged one may be minted for
		// another service.
		oidcToken := envOrDefault(config.OIDCToken, "DEVIN_OIDC_TOKEN", os.Getenv("TFC_WORKLOAD_IDENTITY_TOKEN_DEVIN"))
		if oidcToken == "" {
			resp.Diagnostics.AddError("Missing OIDC token",
				"A service user ID is set, so the provider signs in with OIDC, but no workload identity token was found. Set oidc_token or the DEVIN_OIDC_TOKEN or TFC_WORKLOAD_IDENTITY_TOKEN_DEVIN environment variable.")
			return
		}
		// This only picks which service user to ask for. Devin verifies the
		// token and matches its subject, which carries the run phase, against
		// that service user's federated credentials.
		if planServiceUserID != "" && isPlanPhaseToken(oidcToken) {
			serviceUserID = planServiceUserID
		}
		client.OIDC = &oidcTokenSource{
			BaseURL:       apiURL,
			ServiceUserID: serviceUserID,
			UserAgent:     userAgent,
			// The exchange only mints a token, so it is safe to retry.
			HTTPClient:   client.HTTPClient,
			SubjectToken: oidcToken,
			Now:          time.Now,
		}
		if _, err := client.OIDC.Token(ctx); err != nil {
			resp.Diagnostics.AddError("OIDC sign-in failed",
				fmt.Sprintf("Exchanging the workload identity token for a token of service user %q failed: %s", serviceUserID, err))
			return
		}
	} else if token == "" {
		resp.Diagnostics.AddError("Missing token",
			"Set the token attribute or DEVIN_TOKEN environment variable, or sign in with OIDC by setting service_user_id (or DEVIN_SERVICE_USER_ID).")
		return
	}

	resp.DataSourceData = client
	resp.ResourceData = client
	resp.ListResourceData = client
}

func (p *DevinProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewOrganizationResource,
		NewGitPermissionResource,
		NewPlaybookResource,
		NewAutomationResource,
		NewOncallResponderResource,
		NewKnowledgeNoteResource,
		NewSecretResource,
		NewScheduleResource,
		NewIPAccessListResource,
		NewWebhookIPAccessListResource,
		NewOrgGroupLimitsResource,
		NewIdpGroupResource,
		NewEnterpriseIdpGroupRoleResource,
		NewOrgIdpGroupRoleResource,
		NewEnterpriseKnowledgeNoteResource,
		NewEnterprisePlaybookResource,
		NewOrgTagsResource,
		NewEnterpriseServiceUserRoleResource,
		NewEnterpriseServiceUserAPIKeyResource,
		NewOrgServiceUserRoleResource,
		NewOrgUserRoleResource,
		NewRepositoryIndexingResource,
		NewBlueprintResource,
		NewEnterpriseBlueprintResource,
		NewBlueprintFileResource,
		NewSecurityProfileResource,
		NewEnterpriseSecurityProfileResource,
		NewSecurityProfileSettingsResource,
		NewEnterpriseSecurityProfileSettingsResource,
	}
}

func (p *DevinProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewGitConnectionsDataSource,
		NewRolesDataSource,
		NewOrganizationsDataSource,
		NewUsersDataSource,
		NewServiceUsersDataSource,
		NewIdpGroupsDataSource,
		NewKnowledgeFoldersDataSource,
		NewRepositoriesDataSource,
		NewOncallSchemasDataSource,
	}
}

func (p *DevinProvider) ListResources(_ context.Context) []func() list.ListResource {
	return []func() list.ListResource{
		NewOrganizationListResource,
		NewPlaybookListResource,
		NewEnterprisePlaybookListResource,
		NewKnowledgeNoteListResource,
		NewEnterpriseKnowledgeNoteListResource,
		NewSecretListResource,
		NewScheduleListResource,
		NewIdpGroupListResource,
		NewGitPermissionListResource,
	}
}

func envOrDefault(attr types.String, envKey, fallback string) string {
	if !attr.IsNull() && !attr.IsUnknown() {
		return attr.ValueString()
	}
	if v := os.Getenv(envKey); v != "" {
		return v
	}
	return fallback
}
