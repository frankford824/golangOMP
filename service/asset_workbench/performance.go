package assetworkbench

import (
	"context"
	"math"
	"sort"
	"time"

	"workflow/domain"
	"workflow/repo"
)

type PerformanceDashboard struct {
	DateFrom          string           `json:"date_from"`
	DateTo            string           `json:"date_to"`
	CanViewPay        bool             `json:"can_view_pay"`
	ACoefficient      float64          `json:"a_coefficient"`
	DifficultyClasses []string         `json:"difficulty_classes"`
	Daily             []PerformanceRow `json:"daily"`
	RangeTotals       []PerformanceRow `json:"range_totals"`
	Monthly           []PerformanceRow `json:"monthly"`
}

type PerformanceRow struct {
	Period         string             `json:"period"`
	PayeeID        int64              `json:"payee_user_id"`
	Name           string             `json:"name"`
	EmployeeNo     string             `json:"employee_no"`
	WorkerType     string             `json:"worker_type"`
	JobGrade       string             `json:"job_grade"`
	ItemCount      int                `json:"item_count"`
	PageCount      int                `json:"page_count"`
	WorkIndex      float64            `json:"work_index"`
	AdvancedIndex  float64            `json:"advanced_index"`
	ErrorCount     int                `json:"error_count"`
	GrossAmount    *float64           `json:"gross_amount,omitempty"`
	CategoryAmount map[string]float64 `json:"category_amount,omitempty"`
}

func (s *Service) PerformanceDashboard(ctx context.Context, actor domain.RequestActor, start, end string) (*PerformanceDashboard, *domain.AppError) {
	canViewPay := actorHasAny(actor, domain.RoleAssetSettlement, domain.RoleSuperAdmin)
	if !canViewPay && !actorHasAny(actor, domain.RoleAssetManager) {
		return nil, domain.NewAppError(domain.ErrCodePermissionDenied, "需要资产管理或结算权限。", nil)
	}
	from, fromErr := time.ParseInLocation(time.DateOnly, start, s.loc)
	to, toErr := time.ParseInLocation(time.DateOnly, end, s.loc)
	if fromErr != nil || toErr != nil || from.Year() < 1000 || to.Before(from) || to.After(s.nowFn().In(s.loc)) {
		return nil, domain.NewAppError(domain.ErrCodeInvalidRequest, "请选择有效日期区间，结束日期不能晚于今天。", nil)
	}
	if err := s.requireRepo(); err != nil {
		return nil, err
	}
	// Fetch the previous calendar day and month even when they fall outside the filter.
	firstDay := from.AddDate(0, 0, -1)
	firstMonth := from.AddDate(0, -1, 1-from.Day()).Format("2006-01")
	lastMonth := to.Format("2006-01")
	facts, err := s.repo.ReadPerformanceFacts(ctx, firstDay, to.AddDate(0, 0, 1), firstMonth, lastMonth)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternalError, "管理看板数据加载失败，请稍后重试。", nil)
	}
	classes := map[string]struct{}{}
	ranks, coefficients, appErr := s.settlementReportDifficultyConfig(ctx, classes)
	if appErr != nil {
		return nil, appErr
	}
	coefficient := func(class string) float64 {
		if value, exists := coefficients[class]; exists {
			return value
		}
		return defaultDifficultyCoefficient(class)
	}
	result := &PerformanceDashboard{DateFrom: start, DateTo: end, CanViewPay: canViewPay, ACoefficient: coefficient("A")}
	daily, totals, monthly := performanceBuckets{}, performanceBuckets{}, performanceBuckets{}
	rangePeriod := start + "/" + end
	firstDate := firstDay.Format(time.DateOnly)
	for _, fact := range facts {
		inMonth := fact.BusinessMonth >= firstMonth && fact.BusinessMonth <= lastMonth
		if fact.ErrorCount > 0 {
			if inMonth {
				monthly.person(fact.BusinessMonth, fact).ErrorCount += fact.ErrorCount
			}
			continue
		}
		class := settlementReportDifficultyClass(fact.DifficultyClass)
		weight := coefficient(class)
		day := fact.WorkDate
		if day == "" {
			day = fact.WorkTime.In(s.loc).Format(time.DateOnly)
		}
		if day >= firstDate && day <= end {
			daily.person(day, fact).addWork(fact.PageCount, weight, result.ACoefficient)
		}
		// Aggregate original units once per worker, excluding the comparison day.
		// A supplement's settlement month can be outside its work-date range.
		if day >= start && day <= end {
			row := totals.person(rangePeriod, fact)
			row.addWork(fact.PageCount, weight, result.ACoefficient)
			if canViewPay {
				row.addAmount(class, fact.AmountUnits)
			}
		}
		if inMonth {
			classes[class] = struct{}{}
			row := monthly.person(fact.BusinessMonth, fact)
			row.addWork(fact.PageCount, weight, result.ACoefficient)
			if canViewPay {
				row.addAmount(class, fact.AmountUnits)
			}
		}
	}
	result.Daily = daily.rows()
	result.RangeTotals = totals.rows()
	result.Monthly = monthly.rows()
	result.DifficultyClasses = settlementReportDifficultyClasses(classes, ranks)
	return result, nil
}

type performanceKey struct {
	period string
	payee  int64
}

type performanceBucket struct {
	PerformanceRow
	indexUnits    int64
	advancedUnits int64
	categoryUnits map[string]int64
}

type performanceBuckets map[performanceKey]*performanceBucket

func (b performanceBuckets) person(period string, fact repo.AssetWorkbenchPerformanceFact) *performanceBucket {
	key := performanceKey{period, fact.PayeeID}
	if b[key] == nil {
		b[key] = &performanceBucket{PerformanceRow: PerformanceRow{
			Period: period, PayeeID: fact.PayeeID, Name: fact.Name, EmployeeNo: fact.EmployeeNo,
			WorkerType: fact.WorkerType, JobGrade: fact.JobGrade,
		}}
	}
	return b[key]
}

func (b *performanceBucket) addWork(pages int, coefficient, threshold float64) {
	b.ItemCount++
	b.PageCount += pages
	units := int64(math.Round(coefficient * 10000))
	b.indexUnits += units
	if coefficient >= threshold {
		b.advancedUnits += units
	}
}

func (b *performanceBucket) addAmount(class string, units int64) {
	if b.categoryUnits == nil {
		b.categoryUnits = make(map[string]int64)
	}
	b.categoryUnits[class] += units
}

// One cent is 100 ledger units. Round directly to cents so an exact half
// cent (e.g. 1.0050 yuan) isn't lost in an intermediate conversion to yuan.
func performanceMoney(units int64) float64 {
	return math.Round(float64(units)/100) / 100
}

func (b performanceBuckets) rows() []PerformanceRow {
	rows := make([]PerformanceRow, 0, len(b))
	for _, bucket := range b {
		row := bucket.PerformanceRow
		row.WorkIndex = float64(bucket.indexUnits) / 10000
		row.AdvancedIndex = float64(bucket.advancedUnits) / 10000
		if bucket.categoryUnits != nil {
			row.CategoryAmount = make(map[string]float64, len(bucket.categoryUnits))
			var total int64
			for class, units := range bucket.categoryUnits {
				row.CategoryAmount[class] = performanceMoney(units)
				total += units
			}
			gross := performanceMoney(total)
			row.GrossAmount = &gross
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Period == rows[j].Period {
			return rows[i].PayeeID < rows[j].PayeeID
		}
		return rows[i].Period > rows[j].Period
	})
	return rows
}
