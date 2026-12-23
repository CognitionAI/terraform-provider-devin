package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/cognitionai/terraform-provider-devin/internal/api"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/oapi-codegen/nullable"
)

func makeNetPolicyObject(t *testing.T, allow []securityProfileNetPolicyDestinationModel) types.Object {
	t.Helper()
	ctx := context.Background()
	allowList, d := types.ListValueFrom(ctx, securityProfileNetPolicyDestinationObjectType, allow)
	if d.HasError() {
		t.Fatalf("build allow list: %v", d)
	}
	obj, d := types.ObjectValueFrom(ctx, securityProfileNetPolicyAttrTypes, securityProfileNetPolicyModel{
		Allow: allowList,
	})
	if d.HasError() {
		t.Fatalf("build net_policy object: %v", d)
	}
	return obj
}

func TestBuildSecurityProfileCreateRequest_NetPolicyWireFormat(t *testing.T) {
	ctx := context.Background()

	t.Run("omitted net_policy omits field so API applies restrictive default instead of failing open", func(t *testing.T) {
		var diags diag.Diagnostics
		req := buildSecurityProfileCreateRequest(ctx, securityProfileFields{
			Name:                 types.StringValue("Default Egress"),
			NetPolicy:            types.ObjectNull(securityProfileNetPolicyAttrTypes),
			GitAccessLevel:       types.StringValue("read_write"),
			EnforcementLevel:     types.StringValue("recommended"),
			DevinMcpReadOnly:     types.BoolValue(false),
			RemoveGithubCliToken: types.BoolValue(true),
		}, &diags)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}

		raw, err := json.Marshal(req)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		var decoded map[string]any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if _, present := decoded["net_policy"]; present {
			t.Fatalf("expected net_policy to be omitted when unset, got raw=%s", string(raw))
		}
	})

	t.Run("deny-all net_policy serializes as empty allow array", func(t *testing.T) {
		var diags diag.Diagnostics
		denyAllWire := buildSecurityProfileNetPolicy(ctx, makeNetPolicyObject(t, []securityProfileNetPolicyDestinationModel{}), &diags)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		raw, err := json.Marshal(denyAllWire)
		if err != nil {
			t.Fatalf("marshal deny-all: %v", err)
		}
		if string(raw) != `{"allow":[]}` {
			t.Fatalf("expected deny-all {\"allow\":[]}, got %s", string(raw))
		}
	})

	t.Run("allowlist serializes hostname, ipv4, and ipv6 destinations to wire JSON", func(t *testing.T) {
		var diags diag.Diagnostics
		wire := buildSecurityProfileNetPolicy(ctx, makeNetPolicyObject(t, []securityProfileNetPolicyDestinationModel{
			{Hostname: types.StringValue("*.github.com"), IPv4: types.StringNull(), IPv6: types.StringNull()},
			{Hostname: types.StringNull(), IPv4: types.StringValue("203.0.113.0/24"), IPv6: types.StringNull()},
			{Hostname: types.StringNull(), IPv4: types.StringNull(), IPv6: types.StringValue("2001:db8::/32")},
		}), &diags)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		raw, err := json.Marshal(wire)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		want := `{"allow":[{"hostname":"*.github.com"},{"ipv4":"203.0.113.0/24"},{"ipv6":"2001:db8::/32"}]}`
		if string(raw) != want {
			t.Fatalf("got %s, want %s", string(raw), want)
		}
	})

	t.Run("mapSecurityProfileNetPolicy decodes wire JSON destinations", func(t *testing.T) {
		var wire nullable.Nullable[api.SecurityProfileNetPolicy]
		if err := json.Unmarshal([]byte(`{"allow":[{"hostname":"*.github.com"},{"ipv4":"203.0.113.0/24"},{"ipv6":"2001:db8::/32"}]}`), &wire); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		var diags diag.Diagnostics
		obj := mapSecurityProfileNetPolicy(ctx, wire, &diags)
		if diags.HasError() || obj.IsNull() {
			t.Fatalf("unexpected map error: diags=%v obj=%v", diags, obj)
		}
		want := makeNetPolicyObject(t, []securityProfileNetPolicyDestinationModel{
			{Hostname: types.StringValue("*.github.com"), IPv4: types.StringNull(), IPv6: types.StringNull()},
			{Hostname: types.StringNull(), IPv4: types.StringValue("203.0.113.0/24"), IPv6: types.StringNull()},
			{Hostname: types.StringNull(), IPv4: types.StringNull(), IPv6: types.StringValue("2001:db8::/32")},
		})
		if !obj.Equal(want) {
			t.Fatalf("got %v, want %v", obj, want)
		}
	})
}

func TestValidateSecurityProfileNetPolicy(t *testing.T) {
	ctx := context.Background()

	t.Run("unknown allow list skips validation without error", func(t *testing.T) {
		obj, d := types.ObjectValueFrom(ctx, securityProfileNetPolicyAttrTypes, securityProfileNetPolicyModel{
			Allow: types.ListUnknown(securityProfileNetPolicyDestinationObjectType),
		})
		if d.HasError() {
			t.Fatalf("build unknown allow object: %v", d)
		}
		var diags diag.Diagnostics
		validateSecurityProfileNetPolicy(ctx, obj, &diags)
		if diags.HasError() {
			t.Fatalf("expected no error for unknown allow list, got %v", diags)
		}
	})

	tests := []struct {
		name    string
		dest    securityProfileNetPolicyDestinationModel
		wantErr bool
	}{
		{
			name:    "hostname only",
			dest:    securityProfileNetPolicyDestinationModel{Hostname: types.StringValue("api.github.com"), IPv4: types.StringNull(), IPv6: types.StringNull()},
			wantErr: false,
		},
		{
			name:    "empty destination",
			dest:    securityProfileNetPolicyDestinationModel{Hostname: types.StringNull(), IPv4: types.StringNull(), IPv6: types.StringNull()},
			wantErr: true,
		},
		{
			name:    "multiple destination fields",
			dest:    securityProfileNetPolicyDestinationModel{Hostname: types.StringValue("api.github.com"), IPv4: types.StringValue("10.0.0.1"), IPv6: types.StringNull()},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var diags diag.Diagnostics
			validateSecurityProfileNetPolicy(ctx, makeNetPolicyObject(t, []securityProfileNetPolicyDestinationModel{tc.dest}), &diags)
			if diags.HasError() != tc.wantErr {
				t.Fatalf("wantErr=%v, got diags=%v", tc.wantErr, diags)
			}
		})
	}
}

func TestValidateSecurityProfileChannelAccess(t *testing.T) {
	ctx := context.Background()
	chList, _ := types.ListValueFrom(ctx, securityProfileChannelObjectType, []securityProfileChannelModel{
		{TeamID: types.StringValue("T1"), ChannelID: types.StringValue("C1")},
	})
	emptyList := types.ListValueMust(securityProfileChannelObjectType, []attr.Value{})

	tests := []struct {
		name    string
		mode    string
		ch      types.List
		wantErr bool
	}{
		{name: "specific with channels", mode: "specific", ch: chList, wantErr: false},
		{name: "none with empty channels", mode: "none", ch: emptyList, wantErr: false},
		{name: "none with channels errors", mode: "none", ch: chList, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var diags diag.Diagnostics
			validateSecurityProfileChannelAccess(path.Root("slack_channel_access"), &securityProfileChannelAccessModel{
				Mode:     types.StringValue(tc.mode),
				Channels: tc.ch,
			}, &diags)
			if diags.HasError() != tc.wantErr {
				t.Fatalf("wantErr=%v, got diags=%v", tc.wantErr, diags)
			}
		})
	}
}

func TestValidateDefaultBinding(t *testing.T) {
	tests := []struct {
		name      string
		selection string
		profileID types.String
		wantErr   bool
	}{
		{name: "profile with profile_id", selection: "profile", profileID: types.StringValue("security-profile-24364480e58149da814b3aa2b3d0aa31"), wantErr: false},
		{name: "profile missing profile_id", selection: "profile", profileID: types.StringNull(), wantErr: true},
		{name: "inherit with unexpected profile_id", selection: "inherit", profileID: types.StringValue("security-profile-24364480e58149da814b3aa2b3d0aa31"), wantErr: true},
		{name: "none without profile_id", selection: "none", profileID: types.StringNull(), wantErr: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var diags diag.Diagnostics
			validateDefaultBinding(path.Root("default"), types.StringValue(tc.selection), tc.profileID, &diags)
			if diags.HasError() != tc.wantErr {
				t.Fatalf("wantErr=%v, got diags=%v", tc.wantErr, diags)
			}
		})
	}
}

func TestSecurityProfileSettingsResource_OptionalBlockAndRemoval(t *testing.T) {
	type defaultState struct {
		Selection    string  `json:"selection"`
		ProfileID    *string `json:"profile_id"`
		ProfileScope *string `json:"profile_scope"`
	}
	type settingsState struct {
		Default            defaultState `json:"default"`
		AutomationsDefault defaultState `json:"automations_default"`
	}

	var mu sync.Mutex
	orgScope := "org"
	current := settingsState{
		Default:            defaultState{Selection: "inherit"},
		AutomationsDefault: defaultState{Selection: "inherit"},
	}

	applySelection := func(dst *defaultState, raw map[string]any) {
		sel, _ := raw["selection"].(string)
		dst.Selection = sel
		if sel == "profile" {
			pid, _ := raw["profile_id"].(string)
			dst.ProfileID = &pid
			dst.ProfileScope = &orgScope
		} else {
			dst.ProfileID = nil
			dst.ProfileScope = nil
		}
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v3beta1/organizations/org-e2a868a8a12a4c53809dea41fbf7ee99/security-profile-settings" {
			http.NotFound(w, r)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode(current)
		case http.MethodPatch:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if raw, ok := body["default"].(map[string]any); ok {
				applySelection(&current.Default, raw)
			}
			if raw, ok := body["automations_default"].(map[string]any); ok {
				applySelection(&current.AutomationsDefault, raw)
			}
			_ = json.NewEncoder(w).Encode(current)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	factories := map[string]func() (tfprotov6.ProviderServer, error){
		"devin": providerserver.NewProtocol6WithError(New("test")()),
	}
	providerCfg := fmt.Sprintf(`
provider "devin" {
  token   = "cog_test-key"
  api_url = %q
}
`, srv.URL)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				// Step 1: set only `default`, omit `automations_default`.
				// Post-apply refresh/plan must report zero drift (no perpetual diff).
				Config: providerCfg + `
resource "devin_security_profile_settings" "test" {
  org_id = "org-e2a868a8a12a4c53809dea41fbf7ee99"
  default = {
    selection  = "profile"
    profile_id = "security-profile-24364480e58149da814b3aa2b3d0aa31"
  }
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("devin_security_profile_settings.test", "default.selection", "profile"),
					resource.TestCheckResourceAttr("devin_security_profile_settings.test", "default.profile_id", "security-profile-24364480e58149da814b3aa2b3d0aa31"),
					resource.TestCheckResourceAttr("devin_security_profile_settings.test", "default.profile_scope", "org"),
					resource.TestCheckResourceAttr("devin_security_profile_settings.test", "automations_default.selection", "inherit"),
				),
			},
			{
				// Step 2: add `automations_default`.
				Config: providerCfg + `
resource "devin_security_profile_settings" "test" {
  org_id = "org-e2a868a8a12a4c53809dea41fbf7ee99"
  default = {
    selection  = "profile"
    profile_id = "security-profile-24364480e58149da814b3aa2b3d0aa31"
  }
  automations_default = {
    selection  = "profile"
    profile_id = "security-profile-9852b72404db432a820d0f6d1bd02cc3"
  }
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("devin_security_profile_settings.test", "automations_default.selection", "profile"),
					resource.TestCheckResourceAttr("devin_security_profile_settings.test", "automations_default.profile_id", "security-profile-9852b72404db432a820d0f6d1bd02cc3"),
				),
			},
			{
				// Step 3: remove `automations_default` from HCL — must reset back to `inherit`.
				Config: providerCfg + `
resource "devin_security_profile_settings" "test" {
  org_id = "org-e2a868a8a12a4c53809dea41fbf7ee99"
  default = {
    selection  = "profile"
    profile_id = "security-profile-24364480e58149da814b3aa2b3d0aa31"
  }
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("devin_security_profile_settings.test", "automations_default.selection", "inherit"),
					resource.TestCheckNoResourceAttr("devin_security_profile_settings.test", "automations_default.profile_id"),
				),
			},
		},
	})
}
