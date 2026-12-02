package restful

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestR7IdentityHTTPPolicyAndOverview(t *testing.T) {
	f := newFixture(t, func(c *Config) { c.Security.PasswordMinLength = 16 })
	f.request("GET", "/api/v1/auth/password-policy", "", 401)
	f.request("POST", "/api/v1/auth/login", `{"username":"admin","password":"`+bootstrapPassword+`"}`, 200)
	policy, _ := f.request("GET", "/api/v1/auth/password-policy", "", 200)
	require.EqualValues(t, 16, policy["minLength"])
	require.Len(t, policy["commonPasswords"], 1000)
	denied, _ := f.request("POST", "/api/v1/auth/change-password", `{"currentPassword":"`+bootstrapPassword+`","newPassword":"x"}`, 400)
	require.Equal(t, "SF_PASSWORD_POLICY", denied["code"])
	require.Contains(t, denied["details"].(map[string]any)["rules"], "min_length")
	f.request("POST", "/api/v1/auth/change-password", `{"currentPassword":"`+bootstrapPassword+`","newPassword":"`+changedPassword+`"}`, 200)
	created, _ := f.request("POST", "/api/v1/users", `{"username":"alice","roleIds":[2,3]}`, 200)
	id := idPath(created["user"].(map[string]any)["id"])
	bindings, _ := f.request("GET", "/api/v1/users/"+id+"/bindings", "", 200)
	require.Len(t, bindings["items"], 2)
	identity, _ := f.request("GET", "/api/v1/role-binding-user?username=alice", "", 200)
	require.Equal(t, "alice", identity["username"])
	require.NotContains(t, identity, "email")
	f.request("GET", "/api/v1/role-binding-user?username=ali", "", 404)
	overview, _ := f.request("GET", "/api/v1/users/"+id+"/overview", "", 200)
	require.EqualValues(t, 0, overview["sessions"])
}
func TestR7PasswordConfigurationBounds(t *testing.T) {
	for _, minimum := range []int{0, 7, 1025} {
		c := DefaultConfig()
		c.Security.PasswordMinLength = minimum
		require.Error(t, c.Validate())
	}
	for _, minimum := range []int{8, 12, 1024} {
		c := DefaultConfig()
		c.Security.PasswordMinLength = minimum
		require.NoError(t, c.Validate())
	}
}
