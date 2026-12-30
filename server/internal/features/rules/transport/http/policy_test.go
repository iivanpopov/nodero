package http

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"server/internal/core/apperr"
	"server/internal/core/domain"
	"server/internal/core/transport/http/middleware"
	rulesservice "server/internal/features/rules/service"

	"github.com/danielgtaylor/huma/v2/humatest"
)

type fakeAuthenticator struct {
	session *domain.Session
}

func (a fakeAuthenticator) AuthenticateSession(_ context.Context, _ string) (*domain.Session, error) {
	return a.session, nil
}

type fakePolicyRepo struct {
	rulesservice.RulesRepository

	txCalls           int
	readCalls         int
	memberCalls       int
	lockScheduleCalls []int64
	notMember         bool

	lockScheduleErr error
	lockScopeErr    error
	setGroupErr     error
	setBindingErr   error

	gotGroupPolicyID int64
	gotGroupBinding  domain.Binding

	gotMethod     string
	gotScope      domain.PolicyScope
	gotTargetID   int64
	gotBinding    domain.Binding
	gotForDevice  bool
	gotOwnerID    int64
	listBindings  domain.Bindings
	listGroups    []domain.RuleGroup
	listRules     []domain.Rule
	listSchedules []domain.Schedule
	listVariables map[string][]string
}

func (r *fakePolicyRepo) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	r.txCalls++
	return fn(ctx)
}

func (r *fakePolicyRepo) WithinReadSnapshot(ctx context.Context, fn func(ctx context.Context) error) error {
	r.readCalls++
	return fn(ctx)
}

func (r *fakePolicyRepo) IsWorkspaceMember(_ context.Context, _, _ int64) (bool, error) {
	r.memberCalls++
	return !r.notMember, nil
}

func (r *fakePolicyRepo) LockSchedule(_ context.Context, _, id int64) error {
	r.lockScheduleCalls = append(r.lockScheduleCalls, id)
	return r.lockScheduleErr
}

func (r *fakePolicyRepo) ReadPolicyScope(_ context.Context, workspaceID, id int64, forDevice bool) (domain.PolicyScope, error) {
	r.gotForDevice = forDevice
	r.gotOwnerID = id
	if r.lockScopeErr != nil {
		return domain.PolicyScope{}, r.lockScopeErr
	}
	scope := domain.PolicyScope{WorkspaceID: workspaceID, DeviceGroupID: id}
	if forDevice {
		scope.DeviceID = id
		scope.DeviceGroupID = 100
	}
	return scope, nil
}

func (r *fakePolicyRepo) LockPolicyScope(_ context.Context, workspaceID, id int64, forDevice bool) (domain.PolicyScope, error) {
	return r.ReadPolicyScope(context.Background(), workspaceID, id, forDevice)
}

func (r *fakePolicyRepo) ListBindings(_ context.Context, _ domain.PolicyScope) (domain.Bindings, error) {
	return r.listBindings, nil
}

func (r *fakePolicyRepo) SetGroupPolicy(_ context.Context, _, id int64, binding domain.Binding) error {
	r.gotGroupPolicyID = id
	r.gotGroupBinding = binding
	return r.setGroupErr
}

func (r *fakePolicyRepo) SetDeviceGroupRuleGroupBinding(_ context.Context, scope domain.PolicyScope, ruleGroupID int64, binding domain.Binding) error {
	r.gotMethod = "device-group:rule-group"
	r.gotScope = scope
	r.gotTargetID = ruleGroupID
	r.gotBinding = binding
	return r.setBindingErr
}

func (r *fakePolicyRepo) SetDeviceGroupRuleBinding(_ context.Context, scope domain.PolicyScope, ruleID int64, binding domain.Binding) error {
	r.gotMethod = "device-group:rule"
	r.gotScope = scope
	r.gotTargetID = ruleID
	r.gotBinding = binding
	return r.setBindingErr
}

func (r *fakePolicyRepo) SetDeviceRuleGroupBinding(_ context.Context, scope domain.PolicyScope, ruleGroupID int64, binding domain.Binding) error {
	r.gotMethod = "device:rule-group"
	r.gotScope = scope
	r.gotTargetID = ruleGroupID
	r.gotBinding = binding
	return r.setBindingErr
}

func (r *fakePolicyRepo) SetDeviceRuleBinding(_ context.Context, scope domain.PolicyScope, ruleID int64, binding domain.Binding) error {
	r.gotMethod = "device:rule"
	r.gotScope = scope
	r.gotTargetID = ruleID
	r.gotBinding = binding
	return r.setBindingErr
}

func (r *fakePolicyRepo) ListRuleGroups(_ context.Context, _, _ int64) ([]domain.RuleGroup, error) {
	return r.listGroups, nil
}

func (r *fakePolicyRepo) ListRules(_ context.Context, _, _ int64) ([]domain.Rule, error) {
	return r.listRules, nil
}

func (r *fakePolicyRepo) ListSchedules(_ context.Context, _ int64) ([]domain.Schedule, error) {
	return r.listSchedules, nil
}

func (r *fakePolicyRepo) GetVariablesMap(_ context.Context, _ int64) (map[string][]string, error) {
	return r.listVariables, nil
}

func newTestPolicyAPI(t *testing.T, repo *fakePolicyRepo) humatest.TestAPI {
	t.Helper()
	_, api := humatest.New(t)
	svc := rulesservice.NewRulesService(repo)
	handler := NewRulesHTTPHandler(svc)
	auth := middleware.NewAuthMiddleware(api, fakeAuthenticator{
		session: &domain.Session{UserID: 7},
	})
	handler.Register(api, auth)
	return api
}

const testAuthHeader = "Authorization: Bearer test-token"

func TestPolicyEndpointInvariants(t *testing.T) {
	for _, tt := range []struct {
		name string
		path string
		body map[string]any
	}{
		{
			name: "should reject 400 when clear_schedule is true and schedule_id is provided on binding",
			path: "/workspaces/1/device-groups/2/policies/rule-groups/3",
			body: map[string]any{"override": "on", "schedule_id": 9, "clear_schedule": true},
		},
		{
			name: "should reject 400 when clear_schedule is true and schedule_id is provided on rule-group policy",
			path: "/workspaces/1/rule-groups/3/policy",
			body: map[string]any{"is_active": true, "schedule_id": 9, "clear_schedule": true},
		},
		{
			name: "should reject 400 when override is off and schedule_id is provided",
			path: "/workspaces/1/devices/2/policies/rules/3",
			body: map[string]any{"override": "off", "schedule_id": 9},
		},
		{
			name: "should reject 400 when override is off and clear_schedule is true",
			path: "/workspaces/1/device-groups/2/policies/rules/3",
			body: map[string]any{"override": "off", "clear_schedule": true},
		},
		{
			name: "should reject 400 when override is inherit and schedule_id is provided",
			path: "/workspaces/1/devices/2/policies/rule-groups/3",
			body: map[string]any{"override": "inherit", "schedule_id": 9},
		},
		{
			name: "should reject 400 when override is inherit and clear_schedule is true",
			path: "/workspaces/1/device-groups/2/policies/rules/3",
			body: map[string]any{"override": "inherit", "clear_schedule": true},
		},
		{
			name: "should reject 400 when rule-group policy sets is_active false with schedule_id",
			path: "/workspaces/1/rule-groups/3/policy",
			body: map[string]any{"is_active": false, "schedule_id": 9},
		},
		{
			name: "should reject 400 when rule-group policy sets is_active false with clear_schedule true",
			path: "/workspaces/1/rule-groups/3/policy",
			body: map[string]any{"is_active": false, "clear_schedule": true},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakePolicyRepo{}
			api := newTestPolicyAPI(t, repo)

			resp := api.Put(tt.path, testAuthHeader, tt.body)
			if resp.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", resp.Code, resp.Body.String())
			}
			if repo.txCalls != 0 || repo.memberCalls != 0 {
				t.Fatalf("validation must run before DB access, got tx=%d member=%d", repo.txCalls, repo.memberCalls)
			}
		})
	}
}

func TestPolicySplitRoutesAndBindings(t *testing.T) {
	t.Run("should return 204 and soft-delete binding when override is inherit", func(t *testing.T) {
		repo := &fakePolicyRepo{}
		api := newTestPolicyAPI(t, repo)

		resp := api.Put("/workspaces/1/devices/5/policies/rule-groups/8", testAuthHeader, map[string]any{
			"override": "inherit",
		})
		if resp.Code != http.StatusNoContent {
			t.Fatalf("expected 204, got %d: %s", resp.Code, resp.Body.String())
		}
		if repo.gotMethod != "device:rule-group" || !repo.gotForDevice || repo.gotOwnerID != 5 || repo.gotTargetID != 8 || repo.gotBinding.Override != domain.OverrideInherit {
			t.Fatalf("unexpected repo call: method=%s forDevice=%v owner=%d target=%d binding=%+v",
				repo.gotMethod, repo.gotForDevice, repo.gotOwnerID, repo.gotTargetID, repo.gotBinding)
		}
	})

	t.Run("should return 204 when setting a single rule override on a device-group", func(t *testing.T) {
		repo := &fakePolicyRepo{}
		api := newTestPolicyAPI(t, repo)

		resp := api.Put("/workspaces/1/device-groups/4/policies/rules/12", testAuthHeader, map[string]any{
			"override":    "on",
			"schedule_id": 99,
		})
		if resp.Code != http.StatusNoContent {
			t.Fatalf("expected 204, got %d: %s", resp.Code, resp.Body.String())
		}
		if repo.gotMethod != "device-group:rule" || repo.gotForDevice || repo.gotOwnerID != 4 || repo.gotTargetID != 12 {
			t.Fatalf("unexpected repo call: method=%s forDevice=%v owner=%d target=%d",
				repo.gotMethod, repo.gotForDevice, repo.gotOwnerID, repo.gotTargetID)
		}
		if len(repo.lockScheduleCalls) != 1 || repo.lockScheduleCalls[0] != 99 {
			t.Fatalf("expected LockSchedule(99), got %v", repo.lockScheduleCalls)
		}
	})

	t.Run("should return 204 when setting rule-group policy with clear_schedule", func(t *testing.T) {
		repo := &fakePolicyRepo{}
		api := newTestPolicyAPI(t, repo)

		resp := api.Put("/workspaces/1/rule-groups/6/policy", testAuthHeader, map[string]any{
			"is_active":      true,
			"clear_schedule": true,
		})
		if resp.Code != http.StatusNoContent {
			t.Fatalf("expected 204, got %d: %s", resp.Code, resp.Body.String())
		}
		if repo.gotGroupPolicyID != 6 || repo.gotGroupBinding.Override != domain.OverrideOn || !repo.gotGroupBinding.ClearSchedule {
			t.Fatalf("unexpected group policy call: id=%d binding=%+v", repo.gotGroupPolicyID, repo.gotGroupBinding)
		}
	})

	t.Run("should remove legacy PUT /policies/{scope}/{id} route", func(t *testing.T) {
		repo := &fakePolicyRepo{}
		api := newTestPolicyAPI(t, repo)

		resp := api.Put("/workspaces/1/policies/device-group/4", testAuthHeader, map[string]any{
			"target":    "group",
			"target_id": 6,
			"binding":   map[string]any{"override": "on"},
		})
		if resp.Code != http.StatusMethodNotAllowed && resp.Code != http.StatusNotFound {
			t.Fatalf("expected legacy route to be removed (404/405), got %d", resp.Code)
		}
	})
}

func TestPolicyNotFoundErrors(t *testing.T) {
	for _, tt := range []struct {
		name string
		path string
		body map[string]any
		repo *fakePolicyRepo
	}{
		{
			name: "should return 404 when schedule_id does not exist",
			path: "/workspaces/1/devices/2/policies/rules/3",
			body: map[string]any{"override": "on", "schedule_id": 404},
			repo: &fakePolicyRepo{lockScheduleErr: apperr.ErrNotFound},
		},
		{
			name: "should return 404 when rule_id does not exist",
			path: "/workspaces/1/device-groups/2/policies/rules/404",
			body: map[string]any{"override": "on"},
			repo: &fakePolicyRepo{setBindingErr: apperr.ErrNotFound},
		},
		{
			name: "should return 404 when rule_group_id does not exist",
			path: "/workspaces/1/rule-groups/404/policy",
			body: map[string]any{"is_active": true},
			repo: &fakePolicyRepo{setGroupErr: apperr.ErrNotFound},
		},
		{
			name: "should return 404 when device_id does not exist",
			path: "/workspaces/1/devices/404/policies/rule-groups/3",
			body: map[string]any{"override": "on"},
			repo: &fakePolicyRepo{lockScopeErr: apperr.ErrNotFound},
		},
		{
			name: "should return 404 when device_group_id does not exist",
			path: "/workspaces/1/device-groups/404/policies/rule-groups/3",
			body: map[string]any{"override": "on"},
			repo: &fakePolicyRepo{lockScopeErr: apperr.ErrNotFound},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			api := newTestPolicyAPI(t, tt.repo)
			resp := api.Put(tt.path, testAuthHeader, tt.body)
			if resp.Code != http.StatusNotFound {
				t.Fatalf("expected 404, got %d: %s", resp.Code, resp.Body.String())
			}
		})
	}
}

func TestGetPolicyCompilationError(t *testing.T) {
	t.Run("should return 200 with compilation_error and compiled_count 0 on TemplateError", func(t *testing.T) {
		repo := &fakePolicyRepo{
			listBindings: domain.Bindings{
				Groups: map[int64]domain.Binding{
					1: {Override: domain.OverrideOn, ClearSchedule: true},
				},
			},
			listGroups: []domain.RuleGroup{
				{ID: 1, WorkspaceID: 1, Name: "Apps", IsActive: true, ClearSchedule: true},
			},
			listRules: []domain.Rule{
				{
					ID:            10,
					WorkspaceID:   1,
					Name:          "Fan-out overflow",
					IsActive:      true,
					Collection:    domain.RuleCollectionExe,
					Action:        domain.RuleActionAllow,
					ConditionType: domain.RuleConditionPath,
					Condition:     domain.RuleCondition{Path: &domain.RulePathCondition{Pattern: `C:\{{v}}\{{v}}\app.exe`}},
					GroupIDs:      []int64{1},
				},
			},
			listVariables: map[string][]string{
				"v": {"a1", "a2", "a3", "a4", "a5", "a6", "a7", "a8", "a9"},
			},
		}
		api := newTestPolicyAPI(t, repo)

		resp := api.Get("/workspaces/1/policies/device-group/2", testAuthHeader)
		if resp.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
		}

		var body struct {
			Groups []struct {
				Group struct {
					ClearSchedule bool `json:"clear_schedule"`
				} `json:"group"`
				State struct {
					Binding struct {
						ClearSchedule bool `json:"clear_schedule"`
					} `json:"binding"`
				} `json:"state"`
			} `json:"groups"`
			CompiledCount    int    `json:"compiled_count"`
			CompilationError string `json:"compilation_error"`
		}
		if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if body.CompiledCount != 0 || body.CompilationError == "" {
			t.Fatalf("expected compiled_count=0 and non-empty compilation_error, got %+v", body)
		}
		if len(body.Groups) != 1 || !body.Groups[0].Group.ClearSchedule || !body.Groups[0].State.Binding.ClearSchedule {
			t.Fatalf("expected clear_schedule to be exposed on group and binding DTOs, got %+v", body.Groups)
		}
	})
}
