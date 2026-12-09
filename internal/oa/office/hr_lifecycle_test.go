package office

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
	"workflow/internal/oa/platform"
)

func TestHROfferAndIdentity(t *testing.T) {
	for _, bad := range []any{1.5, json.Number("0.25"), json.Number("-1"), "100"} {
		if validatePay(hrRecord{"pay_mode": "monthly", "regular_base_cents": bad}, true) == nil {
			t.Fatal("accepted invalid cents")
		}
	}
	if usernameStem("林晓雨") != "linxiaoyu" {
		t.Fatal("pinyin")
	}
	if n, e := nextEmployeeNo([]int{0, 2, 9999}); e != nil || n != 1 {
		t.Fatal(n, e)
	}
	if _, e := monthlyOffer(hrRecord{"regular_base_cents": json.Number("9223372036854775807"), "meal_transport_cents": json.Number("1")}); e == nil {
		t.Fatal("overflow")
	}
	t.Setenv("OA_OFFICE_ENCRYPTION_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32)))
	a, e := identityDigest("abcx")
	b, _ := identityDigest(" ABCX ")
	if e != nil || a != b || len(a) != 64 {
		t.Fatal("identity digest")
	}
}

func hrFixture(t *testing.T) *sql.DB {
	t.Helper()
	socket := os.Getenv("OA_HR_TEST_SOCKET")
	if socket == "" {
		t.Skip("set OA_HR_TEST_SOCKET to an isolated MySQL 8 Unix socket")
	}
	cfg := mysql.NewConfig()
	cfg.Net = "unix"
	cfg.Addr = socket
	cfg.User = "root"
	cfg.MultiStatements = true
	cfg.ParseTime = true
	connect := func() *sql.DB {
		c, e := mysql.NewConnector(cfg)
		if e != nil {
			t.Fatal(e)
		}
		return sql.OpenDB(c)
	}
	admin := connect()
	name := "hr_fixture_" + identifier()
	if _, e := admin.Exec("CREATE DATABASE " + name + " CHARACTER SET utf8mb4"); e != nil {
		admin.Close()
		t.Fatal(e)
	}
	t.Cleanup(func() {
		_, e := admin.Exec("DROP DATABASE " + name)
		if e != nil {
			t.Error(e)
		}
		admin.Close()
	})
	cfg.DBName = name
	db := connect()
	t.Cleanup(func() { db.Close() })
	exec := func(q string) {
		t.Helper()
		if _, e := db.Exec(q); e != nil {
			t.Fatalf("fixture SQL: %v", e)
		}
	}
	migration := func(prefix string) string {
		files, e := filepath.Glob("../../../db/migrations/" + prefix + "_*.sql")
		if e != nil || len(files) != 1 {
			t.Fatal(prefix, e)
		}
		b, e := os.ReadFile(files[0])
		if e != nil {
			t.Fatal(e)
		}
		return strings.Split(string(b), "-- ROLLBACK-BEGIN")[0]
	}
	exec(migration("025"))
	exec(migration("032"))
	exec(migration("039_v8"))
	exec(migration("110"))
	exec(`ALTER TABLE users ADD department_id BIGINT,ADD team_id BIGINT,ADD employment_type VARCHAR(32) DEFAULT 'full_time';
 CREATE TABLE org_departments(id BIGINT PRIMARY KEY,name VARCHAR(64),enabled BOOL);
 CREATE TABLE org_teams(id BIGINT PRIMARY KEY,name VARCHAR(64),department_id BIGINT,enabled BOOL);`)
	rbac := migration("124")
	exec(rbac[strings.Index(rbac, "CREATE TABLE auth_permissions"):strings.Index(rbac, "INSERT INTO auth_permissions")])
	exec("INSERT INTO auth_roles(code,name) VALUES ('member','Member'),('department_admin','主管'),('hr_admin','HR'),('general_manager','总经办'),('it','IT')")
	for _, n := range []string{"064", "152", "155", "157", "160", "161", "165"} {
		exec(migration(n))
	}
	exec(`INSERT INTO org_departments VALUES (1,'运营',1),(2,'其他',1); INSERT INTO org_teams VALUES (10,'一组',1,1);
 INSERT INTO users(id,username,display_name,department_id,team_id,password_hash) VALUES (1,'manager','主管',1,10,'fixture'),(2,'hr','人事',1,10,'fixture'),(3,'owner','总经办',1,10,'fixture'),(4,'it','IT',1,10,'fixture');
 INSERT INTO auth_user_role_assignments(user_id,role_id,scope_mode) SELECT 1,id,'own_department' FROM auth_roles WHERE code='department_admin';
 INSERT INTO auth_user_role_assignments(user_id,role_id,scope_mode) SELECT 2,id,'global' FROM auth_roles WHERE code='hr_admin';
 INSERT INTO auth_user_role_assignments(user_id,role_id,scope_mode) SELECT 3,id,'global' FROM auth_roles WHERE code='general_manager';
 INSERT INTO auth_user_role_assignments(user_id,role_id,scope_mode) SELECT 4,id,'global' FROM auth_roles WHERE code='it';
 INSERT INTO oa_office_org_managers(org_kind,org_id,manager_id,version,updated_by) VALUES('department',1,1,1,1);
 INSERT INTO im_conversations(id,channel_key,kind,last_seq) VALUES(1,'hr-group','group',9); INSERT INTO im_groups VALUES(1,1,'测试群');`)
	return db
}

// Exercise the actual HR grants on a disposable principal. Fixture setup and
// assertions use the owner; HTTP requests use the OA writer privileges.
func hrFixtureWriter(t *testing.T, admin *sql.DB) *sql.DB {
	t.Helper()
	var name string
	if e := admin.QueryRow("SELECT DATABASE()").Scan(&name); e != nil {
		t.Fatal(e)
	}
	user := "hr_" + identifier()[:18]
	principal := "'" + user + "'@'localhost'"
	secret := identifier()
	if _, e := admin.Exec("CREATE USER " + principal + " IDENTIFIED BY '" + secret + "'"); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if _, e := admin.Exec("DROP USER " + principal); e != nil {
			t.Error(e)
		}
	})
	// Prior OA migrations already authorize these tables and columns.
	for table, priv := range map[string]string{
		"oa_office_people": "SELECT,INSERT,UPDATE", "oa_office_person_profiles": "SELECT,INSERT,UPDATE", "oa_office_org_managers": "SELECT,INSERT,UPDATE",
		"oa_office_person_events": "SELECT,INSERT", "oa_office_person_contacts": "SELECT,INSERT,UPDATE",
		"oa_office_documents": "SELECT", "oa_office_notifications": "SELECT",
		"users":      "SELECT(id,display_name,employee_no,status,department_id,team_id,department,team,employment_type,is_config_super_admin)",
		"user_roles": "SELECT(user_id,role)", "org_departments": "SELECT(id,name,enabled)", "org_teams": "SELECT(id,name,department_id,enabled)",
		"auth_roles": "SELECT(id,code,archived_at)",
	} {
		if _, e := admin.Exec("GRANT " + priv + " ON " + name + "." + table + " TO " + principal); e != nil {
			t.Fatal(e)
		}
	}
	script := `import runpy,sys
def sql(q):
 if q.startswith("SELECT"):return "1"
 if "TO 'oa_formal_extension'" in q: print(q.replace("'oa_formal_extension'@'localhost'",sys.argv[2])+";")
runpy.run_path("../../../deploy/oa-live/provision.py")["hr_grants"](sql,sys.argv[1],"localhost")`
	grants, e := exec.Command("python3", "-B", "-c", script, name, principal).CombinedOutput()
	if e != nil {
		t.Fatalf("read HR grants: %v", e)
	}
	if _, e = admin.Exec(string(grants)); e != nil {
		t.Fatalf("fixture grant: %v", e)
	}
	cfg := mysql.NewConfig()
	cfg.Net = "unix"
	cfg.Addr = os.Getenv("OA_HR_TEST_SOCKET")
	cfg.User = user
	cfg.Passwd = secret
	cfg.DBName = name
	cfg.ParseTime = true
	connector, e := mysql.NewConnector(cfg)
	if e != nil {
		t.Fatal(e)
	}
	db := sql.OpenDB(connector)
	t.Cleanup(func() { db.Close() })
	return db
}

func TestHRMySQLLifecycle(t *testing.T) {
	db := hrFixture(t)
	t.Setenv("OA_OFFICE_ENCRYPTION_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))
	mux := http.NewServeMux()
	writer := hrFixtureWriter(t, db)
	app := office{db: writer, source: db, bindings: func(context.Context, *int) (map[string]bool, string, []BindingShop, error) {
		return nil, "", []BindingShop{{ID: "T1", Selectable: true}}, nil
	}}
	app.mountHR(mux)
	app.mountFinance(mux)
	call := func(actor platform.Actor, method, path string, body hrRecord, status int) hrRecord {
		t.Helper()
		var raw []byte
		if body != nil {
			raw, _ = json.Marshal(body)
		}
		r := httptest.NewRequest(method, "/oa-api"+path, bytes.NewReader(raw))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, platform.WithActor(r, actor))
		if w.Code != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, status, w.Body.String())
		}
		var env struct{ Data hrRecord }
		dec := json.NewDecoder(w.Body)
		dec.UseNumber()
		if e := dec.Decode(&env); e != nil {
			t.Fatal(e)
		}
		return env.Data
	}
	super := platform.Actor{ID: 2, SuperAdmin: true}
	actor := func(id int64) platform.Actor {
		a := platform.Actor{ID: id, Actions: map[string]bool{}}
		if e := loadHRActions(context.Background(), db, &a); e != nil {
			t.Fatal(e)
		}
		return a
	}
	day := businessDate().Format(time.DateOnly)
	tomorrow := businessDate().AddDate(0, 0, 1).Format(time.DateOnly)
	base := "/onboarding/cases"
	salary := hrRecord{"pay_mode": "monthly", "regular_base_cents": 1199999, "meal_transport_cents": 1}
	create := hrRecord{"candidate_name": "林晓雨", "mobile": "fixture-001", "department_id": 1, "team_id": 10, "job_title": "测试员", "planned_join_date": tomorrow, "offer_salary": salary, "archive": hrRecord{"id_number": "TEST-ID-12345", "bank_account": "TEST-BANK-0099"}, "contract": hrRecord{"contract_type": "fixed_term", "status": "active", "start_date": day, "end_date": tomorrow, "probation_end_date": tomorrow, "legal_entity": "测试主体"}, "submit_immediately": true}
	c := call(super, "POST", base, create, 200)
	path := base + "/" + hrString(c["id"])
	version := hrInt(c["version"])
	call(actor(4), "GET", path, nil, 403)
	call(actor(1), "GET", path+"?reveal=1", nil, 403)
	detail := call(super, "GET", path, nil, 200)
	if len(hrList(detail["approval_steps"])) != 3 || strings.Contains(jsonData(detail), "TEST-ID-12345") {
		t.Fatal("approval route or masking")
	}
	detail = call(super, "GET", path+"?reveal=1", nil, 200)
	if !strings.Contains(jsonData(detail), "TEST-ID-12345") {
		t.Fatal("reveal")
	}
	activity := call(actor(1), "GET", "/finance/notifications", nil, 200)
	if hrInt(activity["approve_count"]) != 1 || !strings.Contains(jsonData(activity["todos"]), "oa_onboarding_case") {
		t.Fatal("missing onboarding approval in activity", activity)
	}
	call(actor(2), "POST", path+"/decision", hrRecord{"action": "approve", "version": version}, 403)
	for _, id := range []int64{1, 2, 3} {
		c = call(actor(id), "POST", path+"/decision", hrRecord{"action": "approve", "version": version}, 200)
		version = hrInt(c["version"])
	}
	if c["status"] != "pre_onboarding" {
		t.Fatal(c["status"])
	}
	if e := runHRAlerts(context.Background(), writer, businessDate()); e != nil {
		t.Fatal(e)
	}
	call(super, "POST", path+"/arrive", hrRecord{"version": 1, "actual_join_date": day}, 409)
	c = call(super, "POST", path+"/arrive", hrRecord{"version": version, "actual_join_date": day}, 200)
	version = hrInt(c["version"])
	preview := call(actor(4), "POST", path+"/provision-preview", nil, 200)
	if preview["suggested_username"] != "linxiaoyu" {
		t.Fatal("preview")
	}
	request := hrRecord{"mode": "auto", "roles": []string{"member"}, "shop_ids": []string{"T1"}, "im_groups": []int{999}, "version": version}
	call(actor(4), "POST", path+"/provision-account", request, 404)
	var count int
	if e := db.QueryRow("SELECT COUNT(*) FROM users WHERE username='linxiaoyu'").Scan(&count); e != nil || count != 0 {
		t.Fatal("partial account", e)
	}
	request["im_groups"] = []int{1}
	res := call(actor(4), "POST", path+"/provision-account", request, 200)
	uid := hrInt(res["user_id"])
	if uid <= 0 || res["one_time_password"] == nil {
		t.Fatal("missing account receipt")
	}
	var hash string
	var required bool
	if e := db.QueryRow("SELECT password_hash,must_change_password FROM users WHERE id=?", uid).Scan(&hash, &required); e != nil || !required || bcrypt.CompareHashAndPassword([]byte(hash), []byte(hrString(res["one_time_password"]))) != nil {
		t.Fatal("stored credential", e)
	}
	replay := call(actor(4), "POST", path+"/provision-account", request, 200)
	if replay["one_time_password"] != nil || hrInt(replay["user_id"]) != uid {
		t.Fatal("unsafe replay")
	}
	c = call(super, "POST", path+"/complete", hrRecord{"version": version + 1}, 200)
	if c["status"] != "completed" {
		t.Fatal("completion")
	}
	employee := fmt.Sprintf("/people/%d/", uid)
	arc := call(super, "GET", employee+"archive", nil, 200)
	call(super, "PUT", employee+"archive", hrRecord{"version": arc["version"], "bank_account": arc["bank_account_masked"]}, 200)
	arc = call(super, "GET", employee+"archive?reveal=1", nil, 200)
	if arc["bank_account"] != "TEST-BANK-0099" {
		t.Fatal("masked update destroyed original")
	}
	for _, route := range []string{"contracts", "compensations"} {
		rows := call(super, "GET", employee+route, nil, 200)
		if hrInt(rows["total"]) != 1 {
			t.Fatal(route)
		}
	}
	call(super, "POST", employee+"compensations", hrRecord{"effective_date": tomorrow, "source_type": "adjustment", "pay_mode": "monthly", "regular_base_cents": 1300000}, 200)
	for i := 0; i < 2; i++ {
		if e := runHRAlerts(context.Background(), writer, businessDate()); e != nil {
			t.Fatal(e)
		}
	}
	for _, table := range []string{"oa_hr_sensitive_views", "oa_hr_reminder_receipts", "im_group_members"} {
		if e := db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); e != nil || count == 0 {
			t.Fatal(table, e)
		}
	}
	list := call(actor(1), "GET", base+"?status=completed", nil, 200)
	if hrInt(list["total"]) != 1 {
		t.Fatal("counts", list["counts"])
	}
	t.Run("scoped view and audited reveal fail closed", func(t *testing.T) {
		create["department_id"] = 2
		create["team_id"] = 0
		create["submit_immediately"] = false
		other := call(super, "POST", base, create, 200)
		call(actor(1), "GET", base+"/"+hrString(other["id"]), nil, 403)
		visible := call(actor(1), "GET", base+"?department_id=2", nil, 200)
		if hrInt(visible["total"]) != 0 {
			t.Fatal("out-of-scope case listed")
		}
		create["department_id"] = 1
		create["team_id"] = 10
		var principal, database string
		if e := writer.QueryRow("SELECT CURRENT_USER(),DATABASE()").Scan(&principal, &database); e != nil {
			t.Fatal(e)
		}
		user, host, ok := strings.Cut(principal, "@")
		if !ok || !strings.HasPrefix(user, "hr_") || host != "localhost" {
			t.Fatal("unexpected fixture user")
		}
		target := "'" + user + "'@'localhost'"
		table := database + ".oa_hr_sensitive_views"
		if _, e := db.Exec("REVOKE INSERT ON " + table + " FROM " + target); e != nil {
			t.Fatal(e)
		}
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/oa-api"+employee+"archive?reveal=1", nil)
		mux.ServeHTTP(w, platform.WithActor(r, super))
		if w.Code != 500 || strings.Contains(w.Body.String(), "TEST-BANK") {
			t.Fatal("sensitive read without audit")
		}
		if _, e := db.Exec("GRANT INSERT ON " + table + " TO " + target); e != nil {
			t.Fatal(e)
		}
	})
	t.Run("contract reminders at both thresholds are idempotent", func(t *testing.T) {
		offset := businessDate().AddDate(0, 0, 30)
		end := offset.Format(time.DateOnly)
		con := call(super, "POST", employee+"contracts", hrRecord{"contract_type": "fixed_term", "legal_entity": "临期测试", "status": "active", "start_date": day, "end_date": end}, 200)
		for _, at := range []time.Time{businessDate(), businessDate(), offset.AddDate(0, 0, -7), offset.AddDate(0, 0, -7)} {
			if e := runHRAlerts(context.Background(), writer, at); e != nil {
				t.Fatal(e)
			}
		}
		var events int
		if e := db.QueryRow("SELECT COUNT(*) FROM notifications WHERE user_id=1 AND notification_type='oa_contract_expiring' AND JSON_UNQUOTE(JSON_EXTRACT(payload,'$.contract_id'))=?", con["id"]).Scan(&events); e != nil || events != 2 {
			t.Fatal("30/7 day alerts", events, e)
		}
	})
	t.Run("draft return resubmit reject and cancel", func(t *testing.T) {
		create["submit_immediately"] = false
		create["mobile"] = "fixture-002"
		draft := call(super, "POST", base, create, 200)
		path := base + "/" + hrString(draft["id"])
		draft = call(super, "PUT", path, hrRecord{"version": 1, "remark": "复核", "offer_salary": hrRecord{"pay_mode": "monthly", "regular_base_cents": 1100000}}, 200)
		pending := call(super, "POST", path+"/submit", hrRecord{"version": draft["version"]}, 200)
		back := call(actor(1), "POST", path+"/decision", hrRecord{"action": "return", "version": pending["version"], "comment": "补充材料"}, 200)
		if back["status"] != "draft" {
			t.Fatal("return")
		}
		pending = call(super, "POST", path+"/submit", hrRecord{"version": back["version"]}, 200)
		denied := call(actor(1), "POST", path+"/decision", hrRecord{"action": "reject", "version": pending["version"]}, 200)
		if denied["status"] != "rejected" {
			t.Fatal("reject")
		}
		cancelled := call(super, "POST", path+"/cancel", hrRecord{"version": denied["version"], "reason": "撤销申请"}, 200)
		if cancelled["status"] != "cancelled" {
			t.Fatal("cancel")
		}
		call(super, "POST", path+"/arrive", hrRecord{"version": cancelled["version"], "actual_join_date": day}, 409)
	})
	t.Run("presets contracts salary history and stale version", func(t *testing.T) {
		preset := call(actor(4), "POST", "/hr/provision-presets", hrRecord{"name": "运营包", "department_name": "运营", "job_title_pattern": "测试", "default_roles": []string{"member"}, "default_im_groups": []int{1}}, 200)
		call(actor(4), "PUT", "/hr/provision-presets/"+hrString(preset["id"]), hrRecord{"username_rule": "pinyin_empno"}, 200)
		presets := call(actor(4), "GET", "/hr/provision-presets", nil, 200)
		if hrInt(presets["total"]) != 1 {
			t.Fatal("preset missing")
		}
		con := call(super, "POST", employee+"contracts", hrRecord{"legal_entity": "测试主体", "contract_type": "fixed_term", "start_date": tomorrow, "status": "active"}, 200)
		cid := hrString(con["id"])
		if hrInt(con["seq_no"]) != 3 {
			t.Fatal("renewal sequence")
		}
		call(super, "PUT", "/hr/contracts/"+cid, hrRecord{"version": 0, "status": "terminated"}, 409)
		call(super, "PUT", "/hr/contracts/"+cid, hrRecord{"version": con["version"], "status": "terminated"}, 200)
		agent := actor(1)
		call(agent, "GET", employee+"compensations", nil, 403)
		pay := call(super, "GET", employee+"compensations", nil, 200)
		older := hrList(pay["items"])[1].(map[string]any)
		if older["end_date"] != day || older["status"] != "superseded" {
			t.Fatal("overlapping salary history")
		}
	})
	t.Run("simultaneous account provisioning returns a single secret", func(t *testing.T) {
		create["archive"] = hrRecord{"id_number": "TEST-RACE"}
		create["mobile"] = "fixture-race"
		create["candidate_name"] = "并发员工"
		create["submit_immediately"] = true
		create["offer_salary"] = hrRecord{"pay_mode": "monthly", "regular_base_cents": 100}
		c := call(super, "POST", base, create, 200)
		path := base + "/" + hrString(c["id"])
		for _, id := range []int64{1, 2} {
			c = call(actor(id), "POST", path+"/decision", hrRecord{"version": c["version"], "action": "approve"}, 200)
		}
		c = call(super, "POST", path+"/arrive", hrRecord{"version": c["version"], "actual_join_date": day}, 200)
		payload, _ := json.Marshal(hrRecord{"mode": "manual", "username": "raceuser", "version": c["version"]})
		type reply struct {
			code int
			body string
		}
		replies := make(chan reply, 2)
		provisioner := actor(4)
		for i := 0; i < 2; i++ {
			go func() {
				r := httptest.NewRequest("POST", "/oa-api"+path+"/provision-account", bytes.NewReader(payload))
				w := httptest.NewRecorder()
				mux.ServeHTTP(w, platform.WithActor(r, provisioner))
				replies <- reply{w.Code, w.Body.String()}
			}()
		}
		secrets := 0
		for i := 0; i < 2; i++ {
			r := <-replies
			if r.code != 200 {
				t.Fatal("concurrent provisioning status", r.code)
			}
			if strings.Contains(r.body, "one_time_password") {
				secrets++
			}
		}
		if secrets != 1 {
			t.Fatal("one-time credential count", secrets)
		}
	})
	t.Run("rehire identity match and skip", func(t *testing.T) {
		if _, e := db.Exec("INSERT INTO users(username,mobile,status,password_hash,department_id,employee_no) VALUES('priorfixture','fixture-old','disabled','fixture',1,85)"); e != nil {
			t.Fatal(e)
		}
		var previousID int64
		if e := db.QueryRow("SELECT id FROM users WHERE username='priorfixture'").Scan(&previousID); e != nil {
			t.Fatal(e)
		}
		oldPath := fmt.Sprintf("/people/%d/archive", previousID)
		call(super, "PUT", oldPath, hrRecord{"id_number": "TEST-OLD-I", "bank_account": "TEST-OLD-B"}, 200)
		for _, mode := range []string{"rehire_reactivate", "skip"} {
			create["mobile"] = "fixture-old"
			if mode == "skip" {
				create["mobile"] = "fixture-skip"
			}
			create["archive"] = hrRecord{"gender": "未填"}
			create["submit_immediately"] = true
			c := call(super, "POST", base, create, 200)
			path := base + "/" + hrString(c["id"])
			for _, id := range []int64{1, 2} {
				c = call(actor(id), "POST", path+"/decision", hrRecord{"action": "approve", "version": c["version"]}, 200)
			}
			c = call(super, "POST", path+"/arrive", hrRecord{"version": c["version"], "actual_join_date": day}, 200)
			req := hrRecord{"version": c["version"], "mode": mode}
			if mode == "rehire_reactivate" {
				plan := call(actor(4), "POST", path+"/provision-preview", nil, 200)
				req["reactivate_user_id"] = plan["existing_disabled_user_id"]
				if plan["existing_disabled_username"] != "priorfixture" {
					t.Fatal("missing matched employee")
				}
			}
			res := call(actor(4), "POST", path+"/provision-account", req, 200)
			if mode == "rehire_reactivate" {
				retained := call(super, "GET", oldPath+"?reveal=1", nil, 200)
				if retained["id_number"] != "TEST-OLD-I" || retained["bank_account"] != "TEST-OLD-B" {
					t.Fatal("rehire lost existing sensitive fields")
				}
			}
			if mode == "skip" && res["one_time_password"] != nil {
				t.Fatal("skip created credentials")
			}
			call(super, "POST", path+"/complete", hrRecord{"version": hrInt(c["version"]) + 1}, 200)
		}
	})

}

func TestHRMigrationReapply(t *testing.T) {
	db := hrFixture(t)
	raw, e := os.ReadFile("../../../db/migrations/165_oa_hr_lifecycle.sql")
	if e != nil {
		t.Fatal(e)
	}
	forward, rollback, ok := strings.Cut(string(raw), "-- ROLLBACK-BEGIN")
	if !ok {
		t.Fatal("missing rollback")
	}
	if _, e = db.Exec(rollback); e != nil {
		t.Fatal(e)
	}
	var users, permissions int
	if e = db.QueryRow("SELECT COUNT(*) FROM users").Scan(&users); e != nil || users != 4 {
		t.Fatal("shared users after rollback", users, e)
	}
	if _, e = db.Exec(forward); e != nil {
		t.Fatal(e)
	}
	if e = db.QueryRow("SELECT COUNT(*) FROM auth_permissions WHERE module='people'").Scan(&permissions); e != nil || permissions != 8 {
		t.Fatal("HR grants after reapply", permissions, e)
	}
}
