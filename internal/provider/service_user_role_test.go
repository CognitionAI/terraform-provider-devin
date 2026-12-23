package provider

import (
	"testing"

	"github.com/cognitionai/terraform-provider-devin/internal/api"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/oapi-codegen/nullable"
)

func TestServiceUserRoleForScopeRejectsAmbiguousRefresh(t *testing.T) {
	account := api.RoleAssignment{Role: api.Role{RoleID: "account"}}
	a := api.RoleAssignment{OrgID: nullable.NewNullableWithValue("org"), Role: api.Role{RoleID: "a"}}
	b := api.RoleAssignment{OrgID: a.OrgID, Role: api.Role{RoleID: "b"}}
	for _, assignments := range [][]api.RoleAssignment{{account, a, b}, {b, a, account}} {
		if _, err := serviceUserRoleForScope(assignments, types.StringValue("org")); err == nil {
			t.Fatal("refresh selected one of two roles in the same scope")
		}
		role, err := serviceUserRoleForScope(assignments, types.StringNull())
		if err != nil || role == nil || role.RoleID != account.Role.RoleID {
			t.Fatalf("unrelated org roles affected account refresh: %v, %v", role, err)
		}
	}
}
