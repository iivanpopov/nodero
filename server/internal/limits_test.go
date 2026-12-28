package internal_test

import (
	"reflect"
	"strconv"
	"testing"

	"server/internal/core/domain"
	devicegroupshttp "server/internal/features/devicegroups/transport/http"
	deviceshttp "server/internal/features/devices/transport/http"
	ruleshttp "server/internal/features/rules/transport/http"
	workspaceshttp "server/internal/features/workspaces/transport/http"
)

func TestHTTPDTOTagsMatchDomainLimits(t *testing.T) {
	checks := []struct {
		name string
		typ  reflect.Type
		path []string
		tag  string
		want int
	}{
		{"CreateWorkspaceRequest.Body.Name", reflect.TypeFor[workspaceshttp.CreateWorkspaceRequest](), []string{"Body", "Name"}, "maxLength", domain.MaxWorkspaceNameLen},
		{"UpdateWorkspaceRequest.Body.Name", reflect.TypeFor[workspaceshttp.UpdateWorkspaceRequest](), []string{"Body", "Name"}, "maxLength", domain.MaxWorkspaceNameLen},

		{"CreateDeviceGroupRequest.Body.Name", reflect.TypeFor[devicegroupshttp.CreateDeviceGroupRequest](), []string{"Body", "Name"}, "maxLength", domain.MaxDeviceGroupNameLen},
		{"UpdateDeviceGroupRequest.Body.Name", reflect.TypeFor[devicegroupshttp.UpdateDeviceGroupRequest](), []string{"Body", "Name"}, "maxLength", domain.MaxDeviceGroupNameLen},
		{"CreateAPIKeyRequest.Body.Note", reflect.TypeFor[devicegroupshttp.CreateAPIKeyRequest](), []string{"Body", "Note"}, "maxLength", domain.MaxAPIKeyNoteLen},
		{"UpdateDeviceRequest.Body.Note", reflect.TypeFor[deviceshttp.UpdateDeviceRequest](), []string{"Body", "Note"}, "maxLength", domain.MaxDeviceNoteLen},

		{"CreateRuleGroupRequest.Body.Name", reflect.TypeFor[ruleshttp.CreateRuleGroupRequest](), []string{"Body", "Name"}, "maxLength", domain.MaxRuleGroupNameLen},
		{"CreateRuleGroupRequest.Body.Icon", reflect.TypeFor[ruleshttp.CreateRuleGroupRequest](), []string{"Body", "Icon"}, "maxLength", domain.MaxRuleIconLen},
		{"UpdateRuleGroupRequest.Body.Name", reflect.TypeFor[ruleshttp.UpdateRuleGroupRequest](), []string{"Body", "Name"}, "maxLength", domain.MaxRuleGroupNameLen},
		{"UpdateRuleGroupRequest.Body.Icon", reflect.TypeFor[ruleshttp.UpdateRuleGroupRequest](), []string{"Body", "Icon"}, "maxLength", domain.MaxRuleIconLen},

		{"RulePayloadDTO.Name", reflect.TypeFor[ruleshttp.RulePayloadDTO](), []string{"Name"}, "maxLength", domain.MaxRuleNameLen},
		{"RulePayloadDTO.Icon", reflect.TypeFor[ruleshttp.RulePayloadDTO](), []string{"Icon"}, "maxLength", domain.MaxRuleIconLen},
		{"RulePayloadDTO.UserOrGroupSID", reflect.TypeFor[ruleshttp.RulePayloadDTO](), []string{"UserOrGroupSID"}, "maxLength", domain.MaxRuleSIDLen},
		{"PreviewRulePayloadDTO.Name", reflect.TypeFor[ruleshttp.PreviewRulePayloadDTO](), []string{"Name"}, "maxLength", domain.MaxRuleNameLen},
		{"PreviewRulePayloadDTO.Icon", reflect.TypeFor[ruleshttp.PreviewRulePayloadDTO](), []string{"Icon"}, "maxLength", domain.MaxRuleIconLen},
		{"PreviewRulePayloadDTO.UserOrGroupSID", reflect.TypeFor[ruleshttp.PreviewRulePayloadDTO](), []string{"UserOrGroupSID"}, "maxLength", domain.MaxRuleSIDLen},

		{"CreateVariableRequest.Body.Name", reflect.TypeFor[ruleshttp.CreateVariableRequest](), []string{"Body", "Name"}, "maxLength", domain.MaxVariableNameLen},
		{"CreateVariableRequest.Body.Values", reflect.TypeFor[ruleshttp.CreateVariableRequest](), []string{"Body", "Values"}, "maxItems", domain.MaxTemplateFanOut},
		{"CreateVariableRequest.Body.Values", reflect.TypeFor[ruleshttp.CreateVariableRequest](), []string{"Body", "Values"}, "maxLength", domain.MaxVariableValueLen},
		{"UpdateVariableRequest.Body.Values", reflect.TypeFor[ruleshttp.UpdateVariableRequest](), []string{"Body", "Values"}, "maxItems", domain.MaxTemplateFanOut},
		{"UpdateVariableRequest.Body.Values", reflect.TypeFor[ruleshttp.UpdateVariableRequest](), []string{"Body", "Values"}, "maxLength", domain.MaxVariableValueLen},
	}

	for _, tc := range checks {
		field, ok := lookupField(tc.typ, tc.path)
		if !ok {
			t.Errorf("%s: field path %v not found", tc.name, tc.path)
			continue
		}
		got := field.Tag.Get(tc.tag)
		want := strconv.Itoa(tc.want)
		if got != want {
			t.Errorf("%s: tag %s=%q, want %q", tc.name, tc.tag, got, want)
		}
	}
}

func lookupField(typ reflect.Type, path []string) (reflect.StructField, bool) {
	cur := typ
	for i, name := range path {
		field, ok := cur.FieldByName(name)
		if !ok {
			return reflect.StructField{}, false
		}
		if i == len(path)-1 {
			return field, true
		}
		cur = field.Type
	}
	return reflect.StructField{}, false
}
