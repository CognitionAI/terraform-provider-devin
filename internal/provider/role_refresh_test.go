package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/cognitionai/terraform-provider-devin/internal/api"
)

func TestRefreshedRoleID(t *testing.T) {
	yes, no := true, false
	ownOrg := api.Role{RoleID: "role-own", RoleType: api.RoleRoleTypeOrg, IsDefault: &yes}
	ownEnterprise := api.Role{RoleID: "role-own", RoleType: api.RoleRoleTypeEnterprise, IsDefault: &yes}
	custom := api.Role{RoleID: "role-custom", RoleType: api.RoleRoleTypeOrg, IsDefault: &no}

	cases := []struct {
		name     string
		current  types.String
		assigned api.Role
		want     string
	}{
		{"org alias kept for default org role", types.StringValue("org_member"), ownOrg, "org_member"},
		{"account_member is not kept for default enterprise role", types.StringValue("account_member"), ownEnterprise, "role-own"},
		{"alias replaced when role is not the default", types.StringValue("org_member"), custom, "role-custom"},
		{"import with no prior state reads the real id", types.StringNull(), ownOrg, "role-own"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := refreshedRoleID(tc.current, tc.assigned).ValueString(); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
