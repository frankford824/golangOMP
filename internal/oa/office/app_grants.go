package office

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-sql-driver/mysql"
	"workflow/internal/oa/platform"
)

type catalogApp struct {
	Code   string   `json:"code"`
	Name   string   `json:"name"`
	Levels []string `json:"levels"`
}

type grantPreset struct {
	Code           string                  `json:"code"`
	Name           string                  `json:"name"`
	Description    string                  `json:"description"`
	Apps           map[string]string       `json:"apps"`
	DataVisibility platform.DataVisibility `json:"data_visibility"`
}

// UserAppGrants is the resolved workbench grant for one person.
type UserAppGrants struct {
	UserID         int64                   `json:"user_id"`
	Source         string                  `json:"source"`
	Apps           map[string]string       `json:"apps"`
	DataVisibility platform.DataVisibility `json:"data_visibility"`
	UpdatedAt      string                  `json:"updated_at,omitempty"`
}

type grantSnapshot struct {
	Apps           map[string]string       `json:"apps"`
	DataVisibility platform.DataVisibility `json:"data_visibility"`
}

var appCatalog = []catalogApp{
	{Code: "commerce_orders", Name: "电商订单", Levels: []string{"none", "view"}},
	{Code: "scm_inventory", Name: "云仓库存", Levels: []string{"none", "view", "manage"}},
	{Code: "design_tasks", Name: "设计任务", Levels: []string{"none", "requester", "designer", "manager"}},
	{Code: "material_library", Name: "素材库", Levels: []string{"none", "view", "manage"}},
	{Code: "custom_delivery", Name: "定制交付", Levels: []string{"none", "submit", "manage"}},
	{Code: "piecework_settlement", Name: "计件结算", Levels: []string{"none", "self", "settlement", "admin"}},
	{Code: "finance_approval", Name: "财务审批", Levels: []string{"none", "submit", "approve"}},
	{Code: "org_management", Name: "组织管理", Levels: []string{"none", "hr", "executive", "super"}},
}

var builtinPresets = []grantPreset{
	{
		Code: "preset_ops", Name: "电商运营", Description: "查看负责店铺的订单，发起设计需求、浏览素材并提交财务申请",
		Apps:           map[string]string{"commerce_orders": "view", "design_tasks": "requester", "material_library": "view", "finance_approval": "submit"},
		DataVisibility: platform.DataVisibility{ShopScopeMode: "assigned", CanViewCost: false, SettlementVisible: false, PeopleScope: "self"},
	},
	{
		Code: "preset_designer", Name: "常规视觉设计师", Description: "承接常规设计任务，浏览素材并提交财务申请",
		Apps:           map[string]string{"design_tasks": "designer", "material_library": "view", "finance_approval": "submit"},
		DataVisibility: platform.DataVisibility{ShopScopeMode: "none", CanViewCost: false, SettlementVisible: false, PeopleScope: "self"},
	},
	{
		Code: "preset_custom_outsource", Name: "定制外包美工", Description: "提交定制交付，并查看本人计件结算",
		Apps:           map[string]string{"custom_delivery": "submit", "piecework_settlement": "self"},
		DataVisibility: platform.DataVisibility{ShopScopeMode: "none", CanViewCost: false, SettlementVisible: true, PeopleScope: "self"},
	},
	{
		Code: "preset_warehouse_scm", Name: "云仓与采购", Description: "管理云仓库存与采购，查看订单和素材",
		Apps:           map[string]string{"scm_inventory": "manage", "commerce_orders": "view", "material_library": "view"},
		DataVisibility: platform.DataVisibility{ShopScopeMode: "all", CanViewCost: false, SettlementVisible: false, PeopleScope: "self"},
	},
	{
		Code: "preset_finance_hr", Name: "财务与结算", Description: "审批财务申请，管理计件结算与人事范围",
		Apps:           map[string]string{"finance_approval": "approve", "commerce_orders": "view", "piecework_settlement": "admin", "org_management": "hr"},
		DataVisibility: platform.DataVisibility{ShopScopeMode: "all", CanViewCost: true, SettlementVisible: true, PeopleScope: "company"},
	},
	{
		Code: "preset_executive", Name: "管理层", Description: "查看经营并管理库存、设计、素材、定制、结算、财务与组织",
		Apps: map[string]string{
			"commerce_orders": "view", "scm_inventory": "manage", "design_tasks": "manager", "material_library": "manage",
			"custom_delivery": "manage", "piecework_settlement": "admin", "finance_approval": "approve", "org_management": "executive",
		},
		DataVisibility: platform.DataVisibility{ShopScopeMode: "all", CanViewCost: true, SettlementVisible: true, PeopleScope: "company"},
	},
}

var bridgedRoleCodes = []string{
	"operations", "designer", "customization_operator", "auditor", "design_director",
	"asset_submitter", "asset_manager", "asset_settlement", "asset_template_admin",
	"asset_profile_admin", "warehouse_asset_reader",
}

func (app office) mountAppGrants(mux *http.ServeMux) {
	mux.HandleFunc("GET /oa-api/apps/catalog", app.appCatalog)
	mux.HandleFunc("GET /oa-api/people/{id}/app-grants", app.readAppGrants)
	mux.HandleFunc("PUT /oa-api/people/{id}/app-grants", app.writeAppGrants)
	mux.HandleFunc("POST /oa-api/people/{id}/app-grants/apply-preset", app.applyAppPreset)
}

func (app office) appCatalog(w http.ResponseWriter, r *http.Request) {
	if platform.ActorFrom(r).ID <= 0 {
		platform.Error(w, 401, "请登录运营平台")
		return
	}
	presets := make([]grantPreset, len(builtinPresets))
	for i, preset := range builtinPresets {
		preset.Apps = cloneApps(preset.Apps)
		presets[i] = preset
	}
	platform.JSON(w, 200, map[string]any{"apps": appCatalog, "presets": presets})
}

func (app office) readAppGrants(w http.ResponseWriter, r *http.Request) {
	actor := platform.ActorFrom(r)
	id := number(r.PathValue("id"))
	if id <= 0 {
		bad(w, "人员无效")
		return
	}
	if !canReadAppGrants(actor, id) {
		deny(w)
		return
	}
	exists, err := app.userExists(r.Context(), id)
	if err != nil {
		internal(w)
		return
	}
	if !exists {
		missing(w)
		return
	}
	super, roles, err := app.legacyIdentity(r.Context(), id)
	if err != nil && !schemaFault(err) {
		internal(w)
		return
	}
	view, err := ResolveUserAppGrants(r.Context(), app.db, app.source, id, roles, nil, super)
	if err != nil {
		internal(w)
		return
	}
	platform.JSON(w, 200, view)
}

type grantWrite struct {
	Apps           map[string]string       `json:"apps"`
	DataVisibility platform.DataVisibility `json:"data_visibility"`
	Reason         string                  `json:"reason"`
}

func (app office) writeAppGrants(w http.ResponseWriter, r *http.Request) {
	actor := platform.ActorFrom(r)
	if !canManageAppGrants(actor) {
		deny(w)
		return
	}
	var body grantWrite
	if !decode(w, r, &body) {
		return
	}
	apps, vis, message := normalizeGrantWrite(body.Apps, body.DataVisibility)
	if message != "" {
		bad(w, message)
		return
	}
	app.saveGrants(w, r, actor, apps, vis, "", body.Reason)
}

func (app office) applyAppPreset(w http.ResponseWriter, r *http.Request) {
	actor := platform.ActorFrom(r)
	if !canManageAppGrants(actor) {
		deny(w)
		return
	}
	var body struct {
		PresetCode string `json:"preset_code"`
		Reason     string `json:"reason"`
	}
	if !decode(w, r, &body) {
		return
	}
	preset, ok := presetByCode(strings.TrimSpace(body.PresetCode))
	if !ok {
		bad(w, "预设不存在")
		return
	}
	app.saveGrants(w, r, actor, expandApps(preset.Apps), preset.DataVisibility, preset.Code, body.Reason)
}

func (app office) saveGrants(w http.ResponseWriter, r *http.Request, actor platform.Actor, apps map[string]string, vis platform.DataVisibility, preset, reason string) {
	id := number(r.PathValue("id"))
	if id <= 0 {
		bad(w, "人员无效")
		return
	}
	reason, ok := cleanReason(reason)
	if !ok {
		bad(w, "说明过长")
		return
	}
	exists, err := app.userExists(r.Context(), id)
	if err != nil {
		internal(w)
		return
	}
	if !exists {
		missing(w)
		return
	}
	if err = app.persistGrants(r.Context(), actor.ID, id, apps, vis, preset, reason); err != nil {
		internal(w)
		return
	}
	platform.JSON(w, 200, UserAppGrants{UserID: id, Source: "explicit", Apps: apps, DataVisibility: vis})
}

func canManageAppGrants(actor platform.Actor) bool {
	return actor.ID > 0 && (actor.SuperAdmin || actor.Actions["access.manage"])
}

func canReadAppGrants(actor platform.Actor, userID int64) bool {
	return actor.ID > 0 && (actor.ID == userID || actor.SuperAdmin || actor.Actions["access.manage"] || actor.Actions["people.manage"])
}

func presetByCode(code string) (grantPreset, bool) {
	for _, preset := range builtinPresets {
		if preset.Code == code {
			return preset, true
		}
	}
	return grantPreset{}, false
}

func expandApps(partial map[string]string) map[string]string {
	out := map[string]string{}
	for _, app := range appCatalog {
		level := "none"
		if partial != nil && partial[app.Code] != "" {
			level = partial[app.Code]
		}
		out[app.Code] = level
	}
	return out
}

func cloneApps(apps map[string]string) map[string]string {
	out := make(map[string]string, len(apps))
	for code, level := range apps {
		out[code] = level
	}
	return out
}

func normalizeGrantWrite(apps map[string]string, vis platform.DataVisibility) (map[string]string, platform.DataVisibility, string) {
	if apps == nil {
		return nil, vis, "应用授权无效"
	}
	out := expandApps(nil)
	for code, level := range apps {
		if !validLevel(code, level) {
			return nil, vis, "应用授权无效"
		}
		out[code] = level
	}
	if !validShop(vis.ShopScopeMode) || !validPeople(vis.PeopleScope) {
		return nil, vis, "数据可见范围无效"
	}
	return out, vis, ""
}

func validLevel(code, level string) bool {
	for _, app := range appCatalog {
		if app.Code == code {
			return slices.Contains(app.Levels, level)
		}
	}
	return false
}

func validShop(mode string) bool {
	return mode == "none" || mode == "assigned" || mode == "all"
}

func validPeople(scope string) bool {
	return scope == "self" || scope == "department" || scope == "company"
}

func cleanReason(reason string) (string, bool) {
	reason = strings.TrimSpace(reason)
	return reason, utf8.RuneCountInString(reason) <= 255
}

func (app office) identityDB() *sql.DB {
	if app.source != nil {
		return app.source
	}
	return app.db
}

func (app office) userExists(ctx context.Context, id int64) (bool, error) {
	db := app.identityDB()
	if db == nil {
		return false, errors.New("identity source unavailable")
	}
	var ok bool
	err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE id=? AND status<>'deleted')", id).Scan(&ok)
	return ok, err
}

func (app office) legacyIdentity(ctx context.Context, id int64) (bool, []string, error) {
	db := app.identityDB()
	if db == nil {
		return false, nil, errors.New("identity source unavailable")
	}
	var super int
	err := db.QueryRowContext(ctx, `SELECT is_config_super_admin OR EXISTS(SELECT 1 FROM user_roles WHERE user_id=users.id AND LOWER(role)='superadmin') OR EXISTS(SELECT 1 FROM auth_user_role_assignments a JOIN auth_roles r ON r.id=a.role_id WHERE a.user_id=users.id AND r.code='super_admin' AND r.archived_at IS NULL) FROM users WHERE id=?`, id).Scan(&super)
	if err != nil {
		return false, nil, err
	}
	rows, err := db.QueryContext(ctx, `SELECT DISTINCT code FROM (
 SELECT r.code FROM auth_user_role_assignments a JOIN auth_roles r ON r.id=a.role_id AND r.archived_at IS NULL WHERE a.user_id=?
 UNION
 SELECT r.code FROM users u JOIN auth_org_role_policies p ON p.enabled=1 AND ((p.subject_type='department' AND p.subject_id=u.department_id) OR (p.subject_type='team' AND p.subject_id=u.team_id)) JOIN auth_roles r ON r.id=p.role_id AND r.archived_at IS NULL WHERE u.id=?
) granted`, id, id)
	if err != nil {
		return super == 1, nil, err
	}
	defer rows.Close()
	var roles []string
	for rows.Next() {
		var code string
		if err = rows.Scan(&code); err != nil {
			return false, nil, err
		}
		roles = append(roles, code)
	}
	return super == 1, roles, rows.Err()
}

// ResolveUserAppGrants returns explicit workbench grants when rows exist.
// A database that has not applied migration 166 falls back to legacy roles.
func ResolveUserAppGrants(ctx context.Context, db, source *sql.DB, userID int64, roles []string, actions map[string]bool, isSuperAdmin bool) (UserAppGrants, error) {
	if db == nil {
		view := deriveUserAppGrants(roles, actions, isSuperAdmin, nil)
		view.UserID = userID
		return view, nil
	}
	view, explicit, err := readExplicitGrants(ctx, db, userID)
	if err != nil {
		return UserAppGrants{}, err
	}
	if explicit {
		view.Source = "explicit"
		view = finalizeGrants(view, roles, isSuperAdmin)
		view.UserID = userID
		return view, nil
	}
	settlement, err := readSettlementVisible(ctx, source, db, userID)
	if err != nil {
		return UserAppGrants{}, err
	}
	view = deriveUserAppGrants(roles, actions, isSuperAdmin, settlement)
	view.UserID = userID
	return view, nil
}

// HydrateActorGrants fills /oa-api/me. Missing grant tables never fail the session.
func HydrateActorGrants(ctx context.Context, db, source *sql.DB, actor platform.Actor) platform.Actor {
	view, err := ResolveUserAppGrants(ctx, db, source, actor.ID, actor.Roles, actor.Actions, actor.SuperAdmin)
	if err != nil {
		view = deriveUserAppGrants(actor.Roles, actor.Actions, actor.SuperAdmin, nil)
		view.UserID = actor.ID
	}
	actor.GrantedApps = view.Apps
	vis := view.DataVisibility
	actor.DataVisibility = &vis
	return actor
}

func readExplicitGrants(ctx context.Context, db *sql.DB, userID int64) (UserAppGrants, bool, error) {
	rows, err := db.QueryContext(ctx, "SELECT app_code, access_level, DATE_FORMAT(updated_at,'%Y-%m-%d %H:%i:%s') FROM oa_user_app_grants WHERE user_id=?", userID)
	if err != nil {
		if missingSchema(err) {
			return UserAppGrants{}, false, nil
		}
		return UserAppGrants{}, false, err
	}
	apps := expandApps(nil)
	found := false
	updated := ""
	for rows.Next() {
		var code, level, at string
		if err = rows.Scan(&code, &level, &at); err != nil {
			rows.Close()
			return UserAppGrants{}, false, err
		}
		if validLevel(code, level) {
			apps[code] = level
		}
		found = true
		if at > updated {
			updated = at
		}
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return UserAppGrants{}, false, err
	}
	if err = rows.Close(); err != nil {
		return UserAppGrants{}, false, err
	}
	var mode, people, at string
	var cost, settlement int
	err = db.QueryRowContext(ctx, "SELECT shop_scope_mode, can_view_cost, settlement_visible, people_scope, DATE_FORMAT(updated_at,'%Y-%m-%d %H:%i:%s') FROM oa_user_data_visibility WHERE user_id=?", userID).Scan(&mode, &cost, &settlement, &people, &at)
	view := UserAppGrants{Apps: apps, DataVisibility: defaultExplicitVisibility()}
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if !found {
			return UserAppGrants{}, false, nil
		}
	case err != nil:
		if missingSchema(err) && !found {
			return UserAppGrants{}, false, nil
		}
		return UserAppGrants{}, false, err
	default:
		found = true
		if !validShop(mode) {
			mode = "assigned"
		}
		if !validPeople(people) {
			people = "self"
		}
		view.DataVisibility = platform.DataVisibility{ShopScopeMode: mode, CanViewCost: cost != 0, SettlementVisible: settlement != 0, PeopleScope: people}
		if at > updated {
			updated = at
		}
	}
	view.UpdatedAt = updated
	return view, found, nil
}

func defaultExplicitVisibility() platform.DataVisibility {
	return platform.DataVisibility{ShopScopeMode: "assigned", SettlementVisible: true, PeopleScope: "self"}
}

func readSettlementVisible(ctx context.Context, source, db *sql.DB, userID int64) (*bool, error) {
	qdb := source
	if qdb == nil {
		qdb = db
	}
	if qdb == nil || userID <= 0 {
		return nil, nil
	}
	var visible int
	err := qdb.QueryRowContext(ctx, "SELECT settlement_visible FROM asset_workbench_profiles WHERE user_id=?", userID).Scan(&visible)
	if errors.Is(err, sql.ErrNoRows) || missingSchema(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	value := visible != 0
	return &value, nil
}

func deriveUserAppGrants(roles []string, actions map[string]bool, super bool, settlement *bool) UserAppGrants {
	apps := expandApps(nil)
	vis := platform.DataVisibility{ShopScopeMode: "none", PeopleScope: "self"}
	for _, role := range roles {
		applyLegacyRole(role, apps, &vis)
	}
	applyLegacyActions(actions, apps, &vis)
	if settlement != nil {
		vis.SettlementVisible = *settlement
	}
	return finalizeGrants(UserAppGrants{Source: "derived", Apps: apps, DataVisibility: vis}, roles, super)
}

func finalizeGrants(view UserAppGrants, roles []string, super bool) UserAppGrants {
	if super || slices.Contains(roles, "super_admin") {
		if view.Apps == nil {
			view.Apps = expandApps(nil)
		}
		for _, app := range appCatalog {
			view.Apps[app.Code] = app.Levels[len(app.Levels)-1]
		}
		view.DataVisibility = platform.DataVisibility{ShopScopeMode: "all", CanViewCost: true, SettlementVisible: true, PeopleScope: "company"}
	}
	return view
}

func applyLegacyRole(role string, apps map[string]string, vis *platform.DataVisibility) {
	switch role {
	case "operations":
		raise(apps, "commerce_orders", "view")
		raise(apps, "design_tasks", "requester")
		raise(apps, "material_library", "view")
		raise(apps, "finance_approval", "submit")
		raiseShop(vis, "assigned")
	case "designer":
		raise(apps, "design_tasks", "designer")
		raise(apps, "material_library", "view")
		raise(apps, "finance_approval", "submit")
	case "customization_operator":
		raise(apps, "custom_delivery", "submit")
		raise(apps, "piecework_settlement", "self")
		vis.SettlementVisible = true
	case "auditor":
		raise(apps, "finance_approval", "approve")
		raise(apps, "commerce_orders", "view")
		raiseShop(vis, "all")
		raisePeople(vis, "company")
		vis.CanViewCost = true
		vis.SettlementVisible = true
	case "design_director":
		raise(apps, "design_tasks", "manager")
		raise(apps, "material_library", "manage")
		raise(apps, "custom_delivery", "manage")
		raise(apps, "finance_approval", "approve")
		raiseShop(vis, "all")
		raisePeople(vis, "department")
		vis.CanViewCost = true
		vis.SettlementVisible = true
	case "asset_submitter":
		raise(apps, "material_library", "view")
		raise(apps, "custom_delivery", "submit")
		raise(apps, "piecework_settlement", "self")
	case "asset_manager":
		raise(apps, "material_library", "manage")
		raise(apps, "custom_delivery", "manage")
		raise(apps, "piecework_settlement", "settlement")
		vis.SettlementVisible = true
	case "asset_settlement":
		raise(apps, "piecework_settlement", "admin")
		vis.SettlementVisible = true
	case "asset_template_admin":
		raise(apps, "material_library", "manage")
	case "asset_profile_admin", "hr_admin":
		raise(apps, "org_management", "hr")
		raisePeople(vis, "company")
	case "warehouse_asset_reader":
		raise(apps, "scm_inventory", "manage")
		raise(apps, "commerce_orders", "view")
		raise(apps, "material_library", "view")
		raiseShop(vis, "all")
	case "department_admin":
		raise(apps, "commerce_orders", "view")
		raise(apps, "design_tasks", "manager")
		raise(apps, "material_library", "manage")
		raise(apps, "org_management", "executive")
		raiseShop(vis, "all")
		raisePeople(vis, "department")
		vis.CanViewCost = true
		vis.SettlementVisible = true
	case "access_admin":
		raise(apps, "org_management", "executive")
		raiseShop(vis, "all")
		raisePeople(vis, "company")
		vis.CanViewCost = true
	case "general_manager":
		if preset, ok := presetByCode("preset_executive"); ok {
			for code, level := range preset.Apps {
				raise(apps, code, level)
			}
			raiseShop(vis, preset.DataVisibility.ShopScopeMode)
			raisePeople(vis, preset.DataVisibility.PeopleScope)
			vis.CanViewCost = vis.CanViewCost || preset.DataVisibility.CanViewCost
			vis.SettlementVisible = vis.SettlementVisible || preset.DataVisibility.SettlementVisible
		}
	}
}

func applyLegacyActions(actions map[string]bool, apps map[string]string, vis *platform.DataVisibility) {
	if len(actions) == 0 {
		return
	}
	if actions["orders.view"] {
		raise(apps, "commerce_orders", "view")
		raiseShop(vis, "assigned")
	}
	// finance.apply and finance.approve are attached to every OA session.
	// They must not promote a person into the approver level.
	if actions["finance.admin"] || actions["finance.pay"] {
		raise(apps, "finance_approval", "approve")
		raiseShop(vis, "all")
		vis.CanViewCost = true
	}
	if actions["finance.report"] {
		raiseShop(vis, "all")
		vis.CanViewCost = true
	}
	if actions["people.manage"] {
		raise(apps, "org_management", "hr")
		raisePeople(vis, "department")
	}
	if actions["access.manage"] {
		raise(apps, "org_management", "executive")
		raiseShop(vis, "all")
		raisePeople(vis, "company")
		vis.CanViewCost = true
	}
}

func raise(apps map[string]string, code, level string) {
	if levelRank(code, level) > levelRank(code, apps[code]) {
		apps[code] = level
	}
}

func levelRank(code, level string) int {
	for _, app := range appCatalog {
		if app.Code == code {
			return slices.Index(app.Levels, level)
		}
	}
	return -1
}

func raiseShop(vis *platform.DataVisibility, mode string) {
	if shopRank(mode) > shopRank(vis.ShopScopeMode) {
		vis.ShopScopeMode = mode
	}
}

func shopRank(mode string) int {
	switch mode {
	case "assigned":
		return 1
	case "all":
		return 2
	default:
		return 0
	}
}

func raisePeople(vis *platform.DataVisibility, scope string) {
	if peopleRank(scope) > peopleRank(vis.PeopleScope) {
		vis.PeopleScope = scope
	}
}

func peopleRank(scope string) int {
	switch scope {
	case "department":
		return 1
	case "company":
		return 2
	default:
		return 0
	}
}

func (app office) persistGrants(ctx context.Context, actorID, userID int64, apps map[string]string, vis platform.DataVisibility, preset, reason string) error {
	if app.db == nil {
		return errors.New("grant store unavailable")
	}
	tx, err := app.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	before, err := explicitSnapshot(ctx, tx, userID)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM oa_user_app_grants WHERE user_id=?", userID); err != nil {
		return err
	}
	if err = insertGrantRows(ctx, tx, userID, actorID, apps); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO oa_user_data_visibility (user_id, shop_scope_mode, can_view_cost, settlement_visible, people_scope, updated_by) VALUES (?,?,?,?,?,?) ON DUPLICATE KEY UPDATE shop_scope_mode=VALUES(shop_scope_mode), can_view_cost=VALUES(can_view_cost), settlement_visible=VALUES(settlement_visible), people_scope=VALUES(people_scope), updated_by=VALUES(updated_by)`, userID, vis.ShopScopeMode, boolArg(vis.CanViewCost), boolArg(vis.SettlementVisible), vis.PeopleScope, actorID); err != nil {
		return err
	}
	after, err := json.Marshal(grantSnapshot{Apps: apps, DataVisibility: vis})
	if err != nil {
		return err
	}
	var prior any
	if before != nil {
		prior, err = json.Marshal(before)
		if err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO oa_app_grant_events (actor_user_id, target_user_id, preset_code, before_json, after_json, reason) VALUES (?,?,?,?,?,?)", actorID, userID, preset, prior, after, reason); err != nil {
		return err
	}
	if err = bridgeLegacyGrants(ctx, tx, actorID, userID, apps, vis); err != nil {
		return err
	}
	return tx.Commit()
}

func explicitSnapshot(ctx context.Context, tx *sql.Tx, userID int64) (*grantSnapshot, error) {
	rows, err := tx.QueryContext(ctx, "SELECT app_code, access_level FROM oa_user_app_grants WHERE user_id=?", userID)
	if err != nil {
		return nil, err
	}
	apps := expandApps(nil)
	found := false
	for rows.Next() {
		var code, level string
		if err = rows.Scan(&code, &level); err != nil {
			rows.Close()
			return nil, err
		}
		if validLevel(code, level) {
			apps[code] = level
		}
		found = true
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	if err = rows.Close(); err != nil {
		return nil, err
	}
	var mode, people string
	var cost, settlement int
	err = tx.QueryRowContext(ctx, "SELECT shop_scope_mode, can_view_cost, settlement_visible, people_scope FROM oa_user_data_visibility WHERE user_id=?", userID).Scan(&mode, &cost, &settlement, &people)
	vis := defaultExplicitVisibility()
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if !found {
			return nil, nil
		}
	case err != nil:
		return nil, err
	default:
		found = true
		vis = platform.DataVisibility{ShopScopeMode: mode, CanViewCost: cost != 0, SettlementVisible: settlement != 0, PeopleScope: people}
	}
	if !found {
		return nil, nil
	}
	return &grantSnapshot{Apps: apps, DataVisibility: vis}, nil
}

func insertGrantRows(ctx context.Context, tx *sql.Tx, userID, actorID int64, apps map[string]string) error {
	var query strings.Builder
	query.WriteString("INSERT INTO oa_user_app_grants (user_id, app_code, access_level, updated_by) VALUES ")
	args := make([]any, 0, len(appCatalog)*4)
	for i, app := range appCatalog {
		if i > 0 {
			query.WriteByte(',')
		}
		query.WriteString("(?,?,?,?)")
		args = append(args, userID, app.Code, apps[app.Code], actorID)
	}
	_, err := tx.ExecContext(ctx, query.String(), args...)
	return err
}

func bridgeLegacyGrants(ctx context.Context, tx *sql.Tx, actorID, userID int64, apps map[string]string, vis platform.DataVisibility) error {
	var roles, memberships, profiles int
	err := tx.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name='auth_user_role_assignments'), (SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name='app_memberships'), (SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name='asset_workbench_profiles')`).Scan(&roles, &memberships, &profiles)
	if err != nil {
		if schemaFault(err) {
			return nil
		}
		return err
	}
	if roles > 0 {
		if err = syncBridgedRoles(ctx, tx, actorID, userID, apps); err != nil {
			if !schemaFault(err) {
				return err
			}
		} else if err = bumpAuthPolicyRevision(ctx, tx, actorID, userID, apps); err != nil && !schemaFault(err) {
			return err
		}
	}
	if memberships > 0 {
		if err = syncWorkbenchMembership(ctx, tx, actorID, userID, apps); err != nil && !schemaFault(err) {
			return err
		}
	}
	if profiles > 0 {
		if _, err = tx.ExecContext(ctx, "UPDATE asset_workbench_profiles SET settlement_visible=?, updated_by=NULLIF(?, 0) WHERE user_id=?", boolArg(vis.SettlementVisible), actorID, userID); err != nil && !schemaFault(err) {
			return err
		}
	}
	return nil
}

func syncBridgedRoles(ctx context.Context, tx *sql.Tx, actorID, userID int64, apps map[string]string) error {
	_, err := tx.ExecContext(ctx, "DELETE a FROM auth_user_role_assignments a JOIN auth_roles r ON r.id=a.role_id WHERE a.user_id=? AND r.code IN ("+quotedCodes(bridgedRoleCodes)+") AND r.code NOT IN ('member','super_admin')", userID)
	if err != nil {
		return err
	}
	for _, code := range legacyRolesFor(apps) {
		if _, err = tx.ExecContext(ctx, `INSERT INTO auth_user_role_assignments (user_id, role_id, scope_mode, source_type, source_ref_id, assigned_by) SELECT ?, r.id, ?, 'direct', 0, NULLIF(?, 0) FROM auth_roles r WHERE r.code=? AND NOT EXISTS (SELECT 1 FROM auth_user_role_assignments existing WHERE existing.user_id=? AND existing.role_id=r.id AND existing.source_type='direct' AND existing.source_ref_id=0)`, userID, assignmentScope(code), actorID, code, userID); err != nil {
			return err
		}
	}
	return nil
}

func bumpAuthPolicyRevision(ctx context.Context, tx *sql.Tx, actorID, userID int64, apps map[string]string) error {
	var rev int64
	if err := tx.QueryRowContext(ctx, "SELECT policy_revision FROM auth_policy_state WHERE singleton_id=1 FOR UPDATE").Scan(&rev); err != nil {
		if errors.Is(err, sql.ErrNoRows) || schemaFault(err) {
			return nil
		}
		return err
	}
	nextRev := rev + 1
	if _, err := tx.ExecContext(ctx, "UPDATE auth_policy_state SET policy_revision=? WHERE singleton_id=1", nextRev); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx,
		"INSERT INTO auth_policy_events(policy_revision,actor_id,action,target_type,target_id,reason,after_json) VALUES(?,?,'app_grants_bridge','user',?,?,?)",
		nextRev, actorID, strconv.FormatInt(userID, 10), "应用授权同步旧角色", jsonData(legacyRolesFor(apps)))
	if schemaFault(err) {
		return nil
	}
	return err
}

func syncWorkbenchMembership(ctx context.Context, tx *sql.Tx, actorID, userID int64, apps map[string]string) error {
	if workbenchActive(apps) {
		_, err := tx.ExecContext(ctx, `INSERT INTO app_memberships (app_code, user_id, status, identity_type, source, opened_by) VALUES ('asset_workbench', ?, 'active', 'staff', 'oa_app_grants', NULLIF(?, 0)) ON DUPLICATE KEY UPDATE status=IF(app_memberships.status='merged', app_memberships.status, 'active'), opened_by=IF(app_memberships.status='pending', VALUES(opened_by), app_memberships.opened_by), updated_at=CURRENT_TIMESTAMP`, userID, actorID)
		return err
	}
	_, err := tx.ExecContext(ctx, "UPDATE app_memberships SET status='disabled', disabled_by=NULLIF(?, 0), disabled_reason='应用授权已关闭素材工作台', updated_at=CURRENT_TIMESTAMP WHERE app_code='asset_workbench' AND user_id=? AND status IN ('active','pending')", actorID, userID)
	return err
}

func workbenchActive(apps map[string]string) bool {
	return (apps["custom_delivery"] != "" && apps["custom_delivery"] != "none") ||
		(apps["piecework_settlement"] != "" && apps["piecework_settlement"] != "none") ||
		apps["material_library"] == "manage"
}

func legacyRolesFor(apps map[string]string) []string {
	var codes []string
	add := func(code string, keep bool) {
		if keep {
			codes = append(codes, code)
		}
	}
	add("operations", apps["commerce_orders"] == "view" && apps["design_tasks"] == "requester" && apps["scm_inventory"] == "none")
	add("designer", apps["design_tasks"] == "designer" || apps["design_tasks"] == "manager")
	add("design_director", apps["design_tasks"] == "manager")
	add("customization_operator", apps["custom_delivery"] == "submit" || apps["custom_delivery"] == "manage")
	add("auditor", apps["finance_approval"] == "approve")
	add("asset_submitter", apps["material_library"] == "view" && apps["custom_delivery"] == "submit" && apps["design_tasks"] == "none")
	add("asset_manager", apps["material_library"] == "manage")
	add("asset_template_admin", apps["material_library"] == "manage")
	add("asset_settlement", apps["piecework_settlement"] == "settlement" || apps["piecework_settlement"] == "admin")
	add("asset_profile_admin", apps["org_management"] == "hr" || apps["org_management"] == "executive" || apps["org_management"] == "super")
	add("warehouse_asset_reader", apps["scm_inventory"] != "" && apps["scm_inventory"] != "none")
	slices.Sort(codes)
	return codes
}

func assignmentScope(code string) string {
	switch code {
	case "operations", "auditor", "asset_manager", "warehouse_asset_reader":
		return "global"
	case "design_director":
		return "own_department"
	default:
		return "self"
	}
}

func quotedCodes(codes []string) string {
	var b strings.Builder
	for i, code := range codes {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('\'')
		b.WriteString(code)
		b.WriteByte('\'')
	}
	return b.String()
}

func boolArg(value bool) int {
	if value {
		return 1
	}
	return 0
}

func missingSchema(err error) bool {
	var my *mysql.MySQLError
	if errors.As(err, &my) && (my.Number == 1054 || my.Number == 1146) {
		return true
	}
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "doesn't exist") || strings.Contains(msg, "no such table") || strings.Contains(msg, "unknown column")
}

func schemaFault(err error) bool {
	if missingSchema(err) {
		return true
	}
	var my *mysql.MySQLError
	if errors.As(err, &my) {
		switch my.Number {
		case 1044, 1142, 1370:
			return true
		}
	}
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "command denied") || strings.Contains(msg, "access denied")
}
