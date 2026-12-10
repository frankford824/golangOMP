package office

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"
	"workflow/internal/oa/platform"
)

func TestAppCatalogMatchesContract(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/oa-api/apps/catalog", nil)
	w := httptest.NewRecorder()
	office{}.appCatalog(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous catalog: %d", w.Code)
	}
	w = httptest.NewRecorder()
	office{}.appCatalog(w, platform.WithActor(req, platform.Actor{ID: 3}))
	var body struct {
		Data struct {
			Apps    []catalogApp  `json:"apps"`
			Presets []grantPreset `json:"presets"`
		} `json:"data"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &body) != nil {
		t.Fatalf("catalog: %d %s", w.Code, w.Body.String())
	}
	if !reflect.DeepEqual(body.Data.Apps, appCatalog) || !reflect.DeepEqual(body.Data.Presets, builtinPresets) {
		t.Fatalf("catalog drifted: %#v", body.Data)
	}
}

func TestLegacyPersonasMatchPresets(t *testing.T) {
	personas := []struct {
		roles  []string
		preset string
	}{
		{[]string{"operations", "member"}, "preset_ops"},
		{[]string{"designer"}, "preset_designer"},
		{[]string{"customization_operator"}, "preset_custom_outsource"},
		{[]string{"warehouse_asset_reader"}, "preset_warehouse_scm"},
		{[]string{"auditor", "asset_settlement", "hr_admin"}, "preset_finance_hr"},
		{[]string{"general_manager"}, "preset_executive"},
	}
	for _, persona := range personas {
		got := deriveUserAppGrants(persona.roles, nil, false, nil)
		if got.Source != "derived" {
			t.Fatalf("%s source %s", persona.preset, got.Source)
		}
		assertPreset(t, got, persona.preset)
	}
	hidden := false
	custom := deriveUserAppGrants([]string{"customization_operator"}, nil, false, &hidden)
	if custom.DataVisibility.SettlementVisible || custom.Apps["piecework_settlement"] != "self" {
		t.Fatalf("profile settlement flag must win: %+v", custom.DataVisibility)
	}
	designer := deriveUserAppGrants([]string{"designer"}, map[string]bool{"finance.apply": true, "finance.approve": true}, false, nil)
	assertPreset(t, designer, "preset_designer")
	blank := deriveUserAppGrants([]string{"member"}, nil, false, nil)
	if blank.Apps["commerce_orders"] != "none" || blank.DataVisibility.ShopScopeMode != "none" || blank.DataVisibility.PeopleScope != "self" {
		t.Fatalf("empty member: %+v", blank)
	}
	super := deriveUserAppGrants([]string{"super_admin"}, nil, false, &hidden)
	if super.Apps["org_management"] != "super" || super.Apps["scm_inventory"] != "manage" || super.Apps["design_tasks"] != "manager" || super.DataVisibility.ShopScopeMode != "all" || !super.DataVisibility.CanViewCost || !super.DataVisibility.SettlementVisible || super.DataVisibility.PeopleScope != "company" {
		t.Fatalf("super ceiling: %+v %+v", super.Apps, super.DataVisibility)
	}
	payer := deriveUserAppGrants(nil, map[string]bool{"finance.pay": true}, false, nil)
	if payer.Apps["finance_approval"] != "approve" || !payer.DataVisibility.CanViewCost {
		t.Fatalf("payer: %+v", payer)
	}
	for _, role := range []struct {
		code, app, level string
	}{
		{"asset_submitter", "custom_delivery", "submit"},
		{"asset_manager", "material_library", "manage"},
		{"asset_template_admin", "material_library", "manage"},
		{"asset_settlement", "piecework_settlement", "admin"},
		{"asset_profile_admin", "org_management", "hr"},
		{"design_director", "design_tasks", "manager"},
		{"department_admin", "org_management", "executive"},
		{"access_admin", "org_management", "executive"},
	} {
		got := deriveUserAppGrants([]string{role.code}, nil, false, nil)
		if got.Apps[role.app] != role.level {
			t.Fatalf("%s -> %s=%s, got %s", role.code, role.app, role.level, got.Apps[role.app])
		}
	}
	if deriveUserAppGrants([]string{"department_admin"}, nil, false, nil).DataVisibility.PeopleScope != "department" {
		t.Fatal("department admin people scope")
	}
	if deriveUserAppGrants([]string{"access_admin"}, nil, false, nil).DataVisibility.PeopleScope != "company" {
		t.Fatal("access admin people scope")
	}
}

func TestPresetBridgeRoles(t *testing.T) {
	want := map[string][]string{
		"preset_ops":              {"operations"},
		"preset_designer":         {"designer"},
		"preset_custom_outsource": {"customization_operator"},
		"preset_warehouse_scm":    {"warehouse_asset_reader"},
		"preset_finance_hr":       {"asset_profile_admin", "asset_settlement", "auditor"},
		"preset_executive": {
			"asset_manager", "asset_profile_admin", "asset_settlement", "asset_template_admin",
			"auditor", "customization_operator", "design_director", "designer", "warehouse_asset_reader",
		},
	}
	active := map[string]bool{
		"preset_ops": false, "preset_designer": false, "preset_custom_outsource": true,
		"preset_warehouse_scm": false, "preset_finance_hr": true, "preset_executive": true,
	}
	for _, preset := range builtinPresets {
		apps := expandApps(preset.Apps)
		if !reflect.DeepEqual(legacyRolesFor(apps), want[preset.Code]) {
			t.Fatalf("%s roles: %v", preset.Code, legacyRolesFor(apps))
		}
		if workbenchActive(apps) != active[preset.Code] {
			t.Fatalf("%s membership active=%v", preset.Code, workbenchActive(apps))
		}
	}
}

func TestExplicitGrantOverridesLegacy(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectQuery("oa_user_app_grants").WithArgs(int64(4)).
		WillReturnRows(sqlmock.NewRows([]string{"code", "level", "updated"}).AddRow("design_tasks", "designer", "2026-12-10 09:00:00"))
	mock.ExpectQuery("oa_user_data_visibility").WithArgs(int64(4)).
		WillReturnRows(sqlmock.NewRows([]string{"mode", "cost", "settlement", "people", "updated"}).AddRow("none", 0, 0, "self", "2026-12-10 09:00:01"))
	got, err := ResolveUserAppGrants(context.Background(), db, nil, 4, []string{"operations"}, map[string]bool{"orders.view": true}, false)
	if err != nil {
		t.Fatal(err)
	}
	if got.Source != "explicit" || got.UpdatedAt != "2026-12-10 09:00:01" || got.UserID != 4 || got.Apps["design_tasks"] != "designer" || got.Apps["commerce_orders"] != "none" || got.DataVisibility.ShopScopeMode != "none" {
		t.Fatalf("explicit row must hide the operations role: %+v %+v", got.Apps, got.DataVisibility)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestSuperAdminCeilingBeatsExplicitRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectQuery("oa_user_app_grants").WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"code", "level", "updated"}).AddRow("design_tasks", "designer", "2026-12-10 09:00:00"))
	mock.ExpectQuery("oa_user_data_visibility").WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"mode", "cost", "settlement", "people", "updated"}).AddRow("none", 0, 0, "self", "2026-12-10 09:00:00"))
	got, err := ResolveUserAppGrants(context.Background(), db, nil, 1, nil, nil, true)
	if err != nil || got.Source != "explicit" || got.Apps["org_management"] != "super" || got.DataVisibility.ShopScopeMode != "all" || !got.DataVisibility.CanViewCost || got.DataVisibility.PeopleScope != "company" {
		t.Fatalf("ceiling: %+v %v", got, err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestResolveWithoutGrantTablesUsesLegacy(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectQuery("oa_user_app_grants").WithArgs(int64(8)).
		WillReturnError(&mysql.MySQLError{Number: 1146, Message: "Table 'oa.oa_user_app_grants' doesn't exist"})
	mock.ExpectQuery("asset_workbench_profiles").WithArgs(int64(8)).WillReturnError(sql.ErrNoRows)
	got, err := ResolveUserAppGrants(context.Background(), db, nil, 8, []string{"operations"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	assertPreset(t, got, "preset_ops")
	mock.ExpectQuery("oa_user_app_grants").WithArgs(int64(8)).WillReturnRows(sqlmock.NewRows([]string{"code", "level", "updated"}))
	mock.ExpectQuery("oa_user_data_visibility").WithArgs(int64(8)).WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("asset_workbench_profiles").WithArgs(int64(8)).WillReturnRows(sqlmock.NewRows([]string{"settlement_visible"}).AddRow(0))
	hidden, err := ResolveUserAppGrants(context.Background(), db, db, 8, []string{"customization_operator"}, nil, false)
	if err != nil || hidden.DataVisibility.SettlementVisible || hidden.Source != "derived" {
		t.Fatalf("profile override: %+v %v", hidden.DataVisibility, err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestAppGrantValidationAndPermissions(t *testing.T) {
	app := office{}
	admin := platform.Actor{ID: 1, SuperAdmin: true}
	reader := platform.Actor{ID: 2, Actions: map[string]bool{"people.manage": true}}
	self := platform.Actor{ID: 9}
	cases := []struct {
		name, method, body string
		actor              platform.Actor
		status             int
	}{
		{"stranger", http.MethodGet, "", platform.Actor{ID: 4}, 403},
		{"reader cannot write", http.MethodPut, `{}`, reader, 403},
		{"self cannot write", http.MethodPost, `{"preset_code":"preset_ops"}`, self, 403},
		{"bad json", http.MethodPut, `{`, admin, 400},
		{"unknown app", http.MethodPut, `{"apps":{"nope":"view"},"data_visibility":{"shop_scope_mode":"none","people_scope":"self"}}`, admin, 400},
		{"bad level", http.MethodPut, `{"apps":{"commerce_orders":"manage"},"data_visibility":{"shop_scope_mode":"assigned","people_scope":"self"}}`, admin, 400},
		{"bad scope", http.MethodPut, `{"apps":{},"data_visibility":{"shop_scope_mode":"global","people_scope":"self"}}`, admin, 400},
		{"missing visibility", http.MethodPut, `{"apps":{}}`, admin, 400},
		{"unknown preset", http.MethodPost, `{"preset_code":"preset_missing"}`, admin, 400},
		{"long reason", http.MethodPut, `{"apps":{},"data_visibility":{"shop_scope_mode":"none","people_scope":"self"},"reason":"` + strings.Repeat("说", 256) + `"}`, admin, 400},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := platform.WithActor(httptest.NewRequest(tc.method, "/oa-api/people/9/app-grants", strings.NewReader(tc.body)), tc.actor)
			req.SetPathValue("id", "9")
			w := httptest.NewRecorder()
			if tc.method == http.MethodGet {
				app.readAppGrants(w, req)
			} else if tc.method == http.MethodPost {
				app.applyAppPreset(w, req)
			} else {
				app.writeAppGrants(w, req)
			}
			if w.Code != tc.status {
				t.Fatalf("status %d body %s", w.Code, w.Body.String())
			}
		})
	}
}

func TestPutAndPresetRoundTrip(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	app := office{db: db, source: db}
	admin := platform.Actor{ID: 1, Actions: map[string]bool{"access.manage": true}}
	expectUserMissing := func() {
		mock.ExpectQuery("status<>").WithArgs(int64(9)).WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(false))
	}
	expectUserMissing()
	req := platform.WithActor(httptest.NewRequest(http.MethodGet, "/oa-api/people/9/app-grants", nil), platform.Actor{ID: 2, Actions: map[string]bool{"people.manage": true}})
	req.SetPathValue("id", "9")
	w := httptest.NewRecorder()
	app.readAppGrants(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("missing person: %d %s", w.Code, w.Body.String())
	}

	expectGrantWrite(mock, 9, false)
	body := `{"apps":{"commerce_orders":"view","design_tasks":"requester","material_library":"view","finance_approval":"submit"},"data_visibility":{"shop_scope_mode":"assigned","can_view_cost":false,"settlement_visible":false,"people_scope":"self"},"reason":"调整运营"}`
	req = platform.WithActor(httptest.NewRequest(http.MethodPut, "/oa-api/people/9/app-grants", strings.NewReader(body)), admin)
	req.SetPathValue("id", "9")
	w = httptest.NewRecorder()
	app.writeAppGrants(w, req)
	var saved struct {
		Data UserAppGrants `json:"data"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &saved) != nil || saved.Data.Source != "explicit" {
		t.Fatalf("put: %d %s", w.Code, w.Body.String())
	}
	assertPreset(t, saved.Data, "preset_ops")

	expectGrantWrite(mock, 9, true)
	mock.ExpectExec("DELETE a FROM auth_user_role_assignments").WithArgs(int64(9)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO auth_user_role_assignments").WithArgs(int64(9), "self", int64(1), "customization_operator", int64(9)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT policy_revision FROM auth_policy_state").WillReturnRows(sqlmock.NewRows([]string{"policy_revision"}).AddRow(int64(42)))
	mock.ExpectExec("UPDATE auth_policy_state SET policy_revision=\\?").WithArgs(int64(43)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO auth_policy_events").WithArgs(int64(43), int64(1), "9", "应用授权同步旧角色", sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO app_memberships").WithArgs(int64(9), int64(1)).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE asset_workbench_profiles").WithArgs(1, int64(1), int64(9)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	req = platform.WithActor(httptest.NewRequest(http.MethodPost, "/oa-api/people/9/app-grants/apply-preset", strings.NewReader(`{"preset_code":"preset_custom_outsource","reason":"入职"}`)), admin)
	req.SetPathValue("id", "9")
	w = httptest.NewRecorder()
	app.applyAppPreset(w, req)
	saved = struct {
		Data UserAppGrants `json:"data"`
	}{}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &saved) != nil {
		t.Fatalf("preset: %d %s", w.Code, w.Body.String())
	}
	assertPreset(t, saved.Data, "preset_custom_outsource")
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestReadDerivedGrantAndMeSerialization(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	app := office{db: db, source: db}
	mock.ExpectQuery("status<>").WithArgs(int64(8)).WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(true))
	mock.ExpectQuery("is_config_super_admin").WithArgs(int64(8)).WillReturnRows(sqlmock.NewRows([]string{"super"}).AddRow(0))
	mock.ExpectQuery("SELECT DISTINCT code").WithArgs(int64(8), int64(8)).WillReturnRows(sqlmock.NewRows([]string{"code"}).AddRow("designer"))
	mock.ExpectQuery("oa_user_app_grants").WithArgs(int64(8)).WillReturnRows(sqlmock.NewRows([]string{"code", "level", "updated"}))
	mock.ExpectQuery("oa_user_data_visibility").WithArgs(int64(8)).WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("asset_workbench_profiles").WithArgs(int64(8)).WillReturnError(sql.ErrNoRows)
	req := platform.WithActor(httptest.NewRequest(http.MethodGet, "/oa-api/people/8/app-grants", nil), platform.Actor{ID: 8})
	req.SetPathValue("id", "8")
	w := httptest.NewRecorder()
	app.readAppGrants(w, req)
	var listed struct {
		Data UserAppGrants `json:"data"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &listed) != nil {
		t.Fatalf("get: %d %s", w.Code, w.Body.String())
	}
	assertPreset(t, listed.Data, "preset_designer")

	mock.ExpectQuery("oa_user_app_grants").WithArgs(int64(7)).WillReturnError(&mysql.MySQLError{Number: 1146, Message: "Table 'oa.oa_user_app_grants' doesn't exist"})
	mock.ExpectQuery("asset_workbench_profiles").WithArgs(int64(7)).WillReturnError(sql.ErrNoRows)
	actor := HydrateActorGrants(context.Background(), db, db, platform.Actor{
		ID: 7, Name: "设计", Roles: []string{"designer", "member"},
		Actions: map[string]bool{"finance.apply": true, "finance.approve": true, "task.view": true},
	})
	w = httptest.NewRecorder()
	platform.JSON(w, 200, actor)
	var me struct {
		Data platform.Actor `json:"data"`
	}
	if json.Unmarshal(w.Body.Bytes(), &me) != nil || me.Data.GrantedApps["design_tasks"] != "designer" || me.Data.GrantedApps["finance_approval"] != "submit" || me.Data.DataVisibility == nil || me.Data.DataVisibility.ShopScopeMode != "none" || me.Data.DataVisibility.SettlementVisible {
		t.Fatalf("me: %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"granted_apps"`) || !strings.Contains(w.Body.String(), `"data_visibility"`) {
		t.Fatalf("me fields: %s", w.Body.String())
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func expectGrantWrite(mock sqlmock.Sqlmock, userID int64, bridge bool) {
	mock.ExpectQuery("status<>").WithArgs(userID).WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(true))
	mock.ExpectBegin()
	mock.ExpectQuery("FROM oa_user_app_grants").WithArgs(userID).WillReturnRows(sqlmock.NewRows([]string{"code", "level"}))
	mock.ExpectQuery("FROM oa_user_data_visibility").WithArgs(userID).WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("DELETE FROM oa_user_app_grants").WithArgs(userID).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO oa_user_app_grants").WillReturnResult(sqlmock.NewResult(0, 8))
	mock.ExpectExec("INSERT INTO oa_user_data_visibility").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO oa_app_grant_events").WillReturnResult(sqlmock.NewResult(1, 1))
	roles, memberships, profiles := 0, 0, 0
	if bridge {
		roles, memberships, profiles = 1, 1, 1
	}
	mock.ExpectQuery("information_schema.tables").WillReturnRows(sqlmock.NewRows([]string{"roles", "memberships", "profiles"}).AddRow(roles, memberships, profiles))
	if !bridge {
		mock.ExpectCommit()
	}
}

func assertPreset(t *testing.T, got UserAppGrants, code string) {
	t.Helper()
	preset, ok := presetByCode(code)
	if !ok {
		t.Fatal(code)
	}
	want := expandApps(preset.Apps)
	if !reflect.DeepEqual(got.Apps, want) || got.DataVisibility != preset.DataVisibility {
		t.Fatalf("%s\napps got %#v\nwant %#v\nvisibility got %+v want %+v", code, got.Apps, want, got.DataVisibility, preset.DataVisibility)
	}
}
