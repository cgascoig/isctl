package oapi

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetBodyParamVars(t *testing.T) {
	vars := getBodyParamVars("ntp.Policy")
	names := []string{}
	for _, v := range vars {
		names = append(names, v.Name)
	}
	expected := []string{
		"SharedScope", "Ancestors", "DomainGroupMoid", "Owners", "Tags", "DisplayNames", "ObjectType",
		"ModTime", "Moid", "VersionContext", "Parent", "PermissionResources", "ClassId", "AccountMoid",
		"CreateTime", "ClassId", "ObjectType", "Description", "Name", "ApplianceAccount", "Organization",
		"Profiles", "ClassId", "ObjectType", "Timezone", "AuthenticatedNtpServers", "Enabled", "NtpServers", "TrustPoints"}
	assert.ElementsMatch(t, names, expected)
}

func TestFindOperation(t *testing.T) {
	op := FindOperation("get", "ntp.Policy")
	assert.NotNil(t, op)
	assert.Equal(t, "GetNtpPolicyList", op.OperationID)

	op = FindOperation("post", "ntp.Policy")
	assert.NotNil(t, op)
	assert.Equal(t, "CreateNtpPolicy", op.OperationID)

	op = FindOperation("patch", "ntp.Policy")
	assert.NotNil(t, op)
	assert.Equal(t, "UpdateNtpPolicy", op.OperationID)

	op = FindOperation("delete", "ntp.Policy")
	assert.NotNil(t, op)
	assert.Equal(t, "DeleteNtpPolicy", op.OperationID)
}

func TestToCamelCase(t *testing.T) {
	assert.Equal(t, "Ntp", ToCamelCase("ntp"))
	assert.Equal(t, "NtpServer", ToCamelCase("ntp-server"))
	assert.Equal(t, "Ntp", ToCamelCase("-ntp"))
	assert.Equal(t, "Ntp", ToCamelCase("ntp-"))
	assert.Equal(t, "Ntp", ToCamelCase("--ntp"))
}

func TestRedundantPrefixes(t *testing.T) {
	f := removeRedundantPrefixes()
	assert.Equal(t, []string{"get", "ntp", "Policy"}, f([]string{"get", "ntp", "GetNtpPolicy"}))

}

func TestListElementType(t *testing.T) {
	v := Var{DataType: "[]string"}
	assert.Equal(t, "string", v.ListElementType())

	v = Var{DataType: "[]NtpPolicy"}
	assert.Equal(t, "NtpPolicy", v.ListElementType())

	v = Var{DataType: "string"}
	assert.Equal(t, "", v.ListElementType())

	v = Var{DataType: ""}
	assert.Equal(t, "", v.ListElementType())
}
