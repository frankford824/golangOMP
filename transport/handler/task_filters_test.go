package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"workflow/domain"
)

func TestParseTaskFilterQueryPriorityDrawing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/tasks?priority=drawing", nil)

	filter, appErr := parseTaskFilterQuery(c)
	if appErr != nil {
		t.Fatalf("parseTaskFilterQuery() error = %+v", appErr)
	}
	if len(filter.Priorities) != 1 || filter.Priorities[0] != domain.TaskPriorityDrawing {
		t.Fatalf("Priorities = %#v, want [drawing]", filter.Priorities)
	}
}

func TestParseTaskFilterQueryCreatedDateRangeUsesShanghaiDayBoundaries(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/tasks?date_from=2026-07-01&date_to=2026-07-01", nil)

	filter, appErr := parseTaskFilterQuery(c)
	if appErr != nil {
		t.Fatalf("parseTaskFilterQuery() error = %+v", appErr)
	}
	if filter.CreatedFrom == nil || filter.CreatedTo == nil {
		t.Fatalf("created range = %+v / %+v, want both boundaries", filter.CreatedFrom, filter.CreatedTo)
	}
	location := time.FixedZone("Asia/Shanghai", 8*60*60)
	wantFrom := time.Date(2026, 7, 1, 0, 0, 0, 0, location)
	wantTo := time.Date(2026, 7, 1, 23, 59, 59, int(time.Second-time.Nanosecond), location)
	if !filter.CreatedFrom.Equal(wantFrom) || !filter.CreatedTo.Equal(wantTo) {
		t.Fatalf("created range = %s / %s, want %s / %s", filter.CreatedFrom, filter.CreatedTo, wantFrom, wantTo)
	}
}

func TestParseTaskFilterQueryRejectsInvertedCreatedDateRange(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/tasks?date_from=2026-07-02&date_to=2026-07-01", nil)

	_, appErr := parseTaskFilterQuery(c)
	if appErr == nil || appErr.Code != domain.ErrCodeInvalidRequest {
		t.Fatalf("parseTaskFilterQuery() error = %+v, want INVALID_REQUEST", appErr)
	}
}

func TestParseTaskFilterQueryOperationalBucket(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/tasks?operational_bucket=handover", nil)

	filter, appErr := parseTaskFilterQuery(c)
	if appErr != nil {
		t.Fatalf("parseTaskFilterQuery() error = %+v", appErr)
	}
	if filter.OperationalBucket != domain.TaskOperationalBucketHandover {
		t.Fatalf("OperationalBucket = %q, want %q", filter.OperationalBucket, domain.TaskOperationalBucketHandover)
	}
}

func TestParseTaskFilterQueryRejectsUnknownOperationalBucket(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/tasks?operational_bucket=unknown", nil)

	_, appErr := parseTaskFilterQuery(c)
	if appErr == nil || appErr.Code != domain.ErrCodeInvalidRequest {
		t.Fatalf("parseTaskFilterQuery() error = %+v, want INVALID_REQUEST", appErr)
	}
	if appErr.Message != "operational_bucket_invalid" {
		t.Fatalf("AppError.Message = %q, want operational_bucket_invalid", appErr.Message)
	}
}

func TestParseTaskFilterQueryPriorityMultiValue(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/tasks?priority=drawing,high", nil)

	filter, appErr := parseTaskFilterQuery(c)
	if appErr != nil {
		t.Fatalf("parseTaskFilterQuery() error = %+v", appErr)
	}
	if len(filter.Priorities) != 2 {
		t.Fatalf("Priorities len = %d, want 2", len(filter.Priorities))
	}
	if filter.Priorities[0] != domain.TaskPriorityDrawing || filter.Priorities[1] != domain.TaskPriorityHigh {
		t.Fatalf("Priorities = %#v, want [drawing high]", filter.Priorities)
	}
}

func TestParseTaskFilterQueryPriorityInvalidReturns400(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/tasks?priority=urgent", nil)

	_, appErr := parseTaskFilterQuery(c)
	if appErr == nil {
		t.Fatal("parseTaskFilterQuery() expected error for invalid priority")
	}
	if appErr.Code != domain.ErrCodeInvalidRequest {
		t.Fatalf("AppError.Code = %q, want %q", appErr.Code, domain.ErrCodeInvalidRequest)
	}
	if appErr.Message != "task_priority_invalid" {
		t.Fatalf("AppError.Message = %q, want task_priority_invalid", appErr.Message)
	}
}

func TestParseTaskFilterQueryAuditor(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/tasks?status=PendingAudit&audit_state=claimed&auditor_id=21&designer_id=17", nil)
	filter, err := parseTaskFilterQuery(c)
	if err != nil || filter.AuditState != domain.TaskAuditClaimed || filter.AuditorID == nil || *filter.AuditorID != 21 || filter.DesignerID == nil || *filter.DesignerID != 17 {
		t.Fatalf("expected distinct reviewer and designer fields: %+v %v", filter, err)
	}
	for _, id := range []string{"-2", "0", "abc"} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodGet, "/v1/tasks?auditor_id="+id, nil)
		if _, err := parseTaskFilterQuery(c); err == nil {
			t.Errorf("accepted invalid reviewer %q", id)
		}
	}
}

func TestParseTaskSelection(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/tasks?person_id=12&person_role=handler&nodes=design,claimed&owner_department_id=7&owner_team_id=21", nil)
	f, e := parseTaskFilterQuery(c)
	if e != nil || f.PersonRole != "handler" || *f.PersonID != 12 || *f.OwnerDepartmentID != 7 || *f.OwnerTeamID != 21 || len(f.Nodes) != 2 {
		t.Fatalf("%+v %v", f, e)
	}
	for _, q := range []string{"person_id=-1", "owner_department_id=0", "owner_team_id=bad"} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodGet, "/v1/tasks?"+q, nil)
		if _, err := parseTaskFilterQuery(c); err == nil {
			t.Errorf("accepted %s", q)
		}
	}
}
