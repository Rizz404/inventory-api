package postgresql

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/oklog/ulid/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// newTestDB opens TEST_DATABASE_URL inside a throwaway schema whose tables are copied (LIKE, no FKs)
// from the migrated public schema, so tests never touch shared rows.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	cfg := &gorm.Config{SkipDefaultTransaction: true, TranslateError: true, Logger: logger.Default.LogMode(logger.Silent)}

	admin, err := gorm.Open(postgres.New(postgres.Config{DSN: dsn}), cfg)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	schema := "t_" + strings.ToLower(ulid.Make().String())
	var tables []string
	if err := admin.Raw(`SELECT table_name FROM information_schema.tables WHERE table_schema = 'public' AND table_type = 'BASE TABLE' AND table_name <> 'goose_db_version'`).Scan(&tables).Error; err != nil {
		t.Fatalf("list tables: %v", err)
	}
	mustExec(t, admin, "CREATE SCHEMA "+schema)
	for _, tbl := range tables {
		mustExec(t, admin, fmt.Sprintf("CREATE TABLE %s.%s (LIKE public.%s INCLUDING ALL)", schema, tbl, tbl))
	}

	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: dsn + sep + "search_path=" + schema + ",public"}), cfg)
	if err != nil {
		t.Fatalf("open schema: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			sqlDB.Close()
		}
		admin.Exec("DROP SCHEMA " + schema + " CASCADE")
		if sqlDB, err := admin.DB(); err == nil {
			sqlDB.Close()
		}
	})
	return db
}

func mustExec(t *testing.T, db *gorm.DB, sql string, args ...any) {
	t.Helper()
	if err := db.Exec(sql, args...).Error; err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

func newID() string { return ulid.Make().String() }

func seedUser(t *testing.T, db *gorm.DB) string {
	id := newID()
	mustExec(t, db, `INSERT INTO users (id, name, email, password_hash, full_name, role) VALUES (?, ?, ?, 'x', 'Test User', 'Admin')`,
		id, "u"+id, id+"@test.local")
	return id
}

func seedCategory(t *testing.T, db *gorm.DB, code string) string {
	id := newID()
	mustExec(t, db, `INSERT INTO categories (id, category_code) VALUES (?, ?)`, id, code)
	return id
}

func seedLocation(t *testing.T, db *gorm.DB) string {
	id := newID()
	mustExec(t, db, `INSERT INTO locations (id, location_code) VALUES (?, ?)`, id, "L"+id[16:])
	return id
}

func seedAsset(t *testing.T, db *gorm.DB, categoryID, name string, price *float64, locationID, userID *string) string {
	id := newID()
	mustExec(t, db, `INSERT INTO assets (id, asset_tag, asset_name, category_id, purchase_price, location_id, assigned_to) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, "T-"+id, name, categoryID, price, locationID, userID)
	return id
}

func ptr[T any](v T) *T { return &v }

func errCode(err error) int {
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return 0
}

func assetCols(t *testing.T, db *gorm.DB, assetID string) (loc, user *string) {
	t.Helper()
	if err := db.Raw(`SELECT location_id, assigned_to FROM assets WHERE id = ?`, assetID).Row().Scan(&loc, &user); err != nil {
		t.Fatalf("read asset: %v", err)
	}
	return loc, user
}

func eqPtr(a *string, b string) bool { return a != nil && *a == b }

// *==================== Item 1: nil translation fields → 400 instead of panic ====================

func TestUpdateNewTranslationWithoutRequiredFieldIsBadRequest(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	user := seedUser(t, db)
	cat := seedCategory(t, db, "C1")
	loc := seedLocation(t, db)
	asset := seedAsset(t, db, cat, "a", nil, nil, nil)
	issue := newID()
	mustExec(t, db, `INSERT INTO issue_reports (id, asset_id, reported_by, issue_type) VALUES (?, ?, ?, 'x')`, issue, asset, user)
	sched := newID()
	mustExec(t, db, `INSERT INTO maintenance_schedules (id, asset_id, maintenance_type, next_scheduled_date, created_by) VALUES (?, ?, 'Preventive', NOW(), ?)`, sched, asset, user)
	rec := newID()
	mustExec(t, db, `INSERT INTO maintenance_records (id, asset_id, maintenance_date) VALUES (?, ?, NOW())`, rec, asset)

	desc := ptr("x")
	_, err := NewCategoryRepository(db).UpdateCategory(ctx, cat, &domain.UpdateCategoryPayload{
		Translations: []domain.UpdateCategoryTranslationPayload{{LangCode: "fr-FR", Description: desc}}})
	if errCode(err) != 400 {
		t.Errorf("category: want 400, got %v", err)
	}
	// LocationName is the only translation field, so a payload without it is skipped (no insert).
	if _, err := NewLocationRepository(db).UpdateLocation(ctx, loc, &domain.UpdateLocationPayload{
		Translations: []domain.UpdateLocationTranslationPayload{{LangCode: "fr-FR"}}}); err != nil {
		t.Errorf("location: %v", err)
	}
	_, err = NewIssueReportRepository(db).UpdateIssueReport(ctx, issue, &domain.UpdateIssueReportPayload{
		Translations: []domain.UpdateIssueReportTranslationPayload{{LangCode: "fr-FR", Description: desc}}})
	if errCode(err) != 400 {
		t.Errorf("issue report: want 400, got %v", err)
	}
	_, err = NewMaintenanceScheduleRepository(db).UpdateSchedule(ctx, sched, &domain.UpdateMaintenanceSchedulePayload{
		Translations: []domain.UpdateMaintenanceScheduleTranslationPayload{{LangCode: "fr-FR", Description: desc}}})
	if errCode(err) != 400 {
		t.Errorf("schedule: want 400, got %v", err)
	}
	_, err = NewMaintenanceRecordRepository(db).UpdateRecord(ctx, rec, &domain.UpdateMaintenanceRecordPayload{
		Translations: []domain.UpdateMaintenanceRecordTranslationPayload{{LangCode: "fr-FR", Notes: desc}}})
	if errCode(err) != 400 {
		t.Errorf("record: want 400, got %v", err)
	}
}

func TestRecoverRepanics(t *testing.T) {
	db := newTestDB(t)
	defer func() {
		if recover() == nil {
			t.Fatal("panic was swallowed")
		}
	}()
	// A nil payload dereference inside the transaction must propagate, not return a zero value + nil error.
	NewCategoryRepository(db).UpdateCategory(context.Background(), newID(), nil)
}

// *==================== Items 2 & 3: movement ↔ asset consistency ====================

func TestAssetMovementAssetConsistency(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	repo := NewAssetMovementRepository(db)
	mover, u1, u2, u3 := seedUser(t, db), seedUser(t, db), seedUser(t, db), seedUser(t, db)
	l1, l2, l3 := seedLocation(t, db), seedLocation(t, db), seedLocation(t, db)
	cat := seedCategory(t, db, "C1")
	asset := seedAsset(t, db, cat, "a", nil, &l1, &u1)
	now := time.Now().UTC()

	// 3a: "from" comes from the locked asset, not the (stale) payload
	m1, err := repo.CreateAssetMovement(ctx, &domain.AssetMovement{AssetID: asset, FromLocationID: &l3, ToLocationID: &l2, MovementDate: now.Add(-2 * time.Hour), MovedBy: mover})
	if err != nil {
		t.Fatal(err)
	}
	if !eqPtr(m1.FromLocationID, l1) || !eqPtr(m1.FromUserID, u1) {
		t.Fatalf("m1 from = %v/%v, want %s/%s", m1.FromLocationID, m1.FromUserID, l1, u1)
	}
	m2, err := repo.CreateAssetMovement(ctx, &domain.AssetMovement{AssetID: asset, ToUserID: &u2, MovementDate: now.Add(-time.Hour), MovedBy: mover})
	if err != nil {
		t.Fatal(err)
	}
	if !eqPtr(m2.FromLocationID, l2) || !eqPtr(m2.FromUserID, u1) {
		t.Fatalf("m2 from = %v/%v", m2.FromLocationID, m2.FromUserID)
	}

	// 3b: updating an older movement does not touch the asset
	if _, err := repo.UpdateAssetMovement(ctx, m1.ID, &domain.UpdateAssetMovementPayload{ToLocationID: &l3}); err != nil {
		t.Fatal(err)
	}
	if loc, _ := assetCols(t, db, asset); !eqPtr(loc, l2) {
		t.Fatalf("asset location changed by non-latest update: %v", loc)
	}
	// 2: latest update writes assets.assigned_to
	if _, err := repo.UpdateAssetMovement(ctx, m2.ID, &domain.UpdateAssetMovementPayload{ToUserID: &u3}); err != nil {
		t.Fatalf("update latest: %v", err)
	}
	if _, user := assetCols(t, db, asset); !eqPtr(user, u3) {
		t.Fatalf("assigned_to = %v, want %s", user, u3)
	}

	// 3c: deleting the latest movement reverts only the fields it changed
	if err := repo.DeleteAssetMovement(ctx, m2.ID); err != nil {
		t.Fatal(err)
	}
	if loc, user := assetCols(t, db, asset); !eqPtr(loc, l2) || !eqPtr(user, u1) {
		t.Fatalf("after delete m2: %v/%v", loc, user)
	}
	if err := repo.DeleteAssetMovement(ctx, m1.ID); err != nil {
		t.Fatal(err)
	}
	if loc, _ := assetCols(t, db, asset); !eqPtr(loc, l1) {
		t.Fatalf("after delete m1: %v", loc)
	}
	if err := repo.DeleteAssetMovement(ctx, newID()); errCode(err) != 404 {
		t.Fatalf("delete missing: want 404, got %v", err)
	}

	// Bulk create chains "from" through the running state; bulk delete reverts newest first
	created, err := repo.BulkCreateAssetMovements(ctx, []domain.AssetMovement{
		{AssetID: asset, ToLocationID: &l2, MovementDate: now, MovedBy: mover},
		{AssetID: asset, ToLocationID: &l3, MovementDate: now.Add(time.Minute), MovedBy: mover},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !eqPtr(created[0].FromLocationID, l1) || !eqPtr(created[1].FromLocationID, l2) {
		t.Fatalf("bulk from = %v, %v", created[0].FromLocationID, created[1].FromLocationID)
	}
	if loc, _ := assetCols(t, db, asset); !eqPtr(loc, l3) {
		t.Fatalf("after bulk create: %v", loc)
	}
	if _, err := repo.BulkDeleteAssetMovements(ctx, []string{created[0].ID, created[1].ID}); err != nil {
		t.Fatal(err)
	}
	if loc, _ := assetCols(t, db, asset); !eqPtr(loc, l1) {
		t.Fatalf("after bulk delete: %v", loc)
	}
}

// *==================== Item 4: keyset cursor pagination with sortBy ====================

func walkCursor(t *testing.T, limit int, fetch func(cursor string) ([]string, error)) []string {
	t.Helper()
	var all []string
	cursor := ""
	for i := 0; i < 50; i++ {
		page, err := fetch(cursor)
		if err != nil {
			t.Fatalf("page %d: %v", i, err)
		}
		all = append(all, page...)
		if len(page) < limit {
			return all
		}
		cursor = page[len(page)-1]
	}
	t.Fatal("cursor walk did not terminate")
	return nil
}

func assertSameOrder(t *testing.T, name string, got, want []string) {
	t.Helper()
	seen := map[string]bool{}
	for _, id := range got {
		if seen[id] {
			t.Errorf("%s: id %s returned twice", name, id)
		}
		seen[id] = true
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("%s order mismatch\n got  %v\n want %v", name, got, want)
	}
}

func TestCursorKeysetPagination(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	cat := seedCategory(t, db, "C1")
	prices := []*float64{ptr(10.0), ptr(10.0), nil, ptr(20.0), nil, ptr(5.0), ptr(20.0), ptr(15.0)}
	names := []string{"b", "a", "b", "c", "a", "d", "b", "c"}
	for i := range prices {
		seedAsset(t, db, cat, names[i], prices[i], nil, nil)
	}
	assets := NewAssetRepository(db)
	const limit = 3

	for _, tc := range []struct {
		field  domain.AssetSortField
		column string
	}{{domain.AssetSortByPurchasePrice, "purchase_price"}, {domain.AssetSortByAssetName, "asset_name"}} {
		for _, order := range []domain.SortOrder{domain.SortOrderAsc, domain.SortOrderDesc} {
			got := walkCursor(t, limit, func(cursor string) ([]string, error) {
				rows, err := assets.GetAssetsCursor(ctx, domain.AssetParams{
					Filters:    &domain.AssetFilterOptions{CategoryID: &cat},
					Sort:       &domain.AssetSortOptions{Field: tc.field, Order: order},
					Pagination: &domain.PaginationOptions{Limit: limit, Cursor: cursor},
				}, "en-US")
				ids := make([]string, len(rows))
				for i, a := range rows {
					ids[i] = a.ID
				}
				return ids, err
			})
			var want []string
			db.Raw(fmt.Sprintf(`SELECT id FROM assets WHERE category_id = ? ORDER BY %s %s NULLS LAST, id DESC`, tc.column, sortDirection(order)), cat).Scan(&want)
			assertSameOrder(t, fmt.Sprintf("assets %s %s", tc.column, order), got, want)

			// Same rows as the offset list (whose tie/NULL order may differ)
			offset, err := assets.GetAssetsPaginated(ctx, domain.AssetParams{
				Filters: &domain.AssetFilterOptions{CategoryID: &cat},
				Sort:    &domain.AssetSortOptions{Field: tc.field, Order: order},
			}, "en-US")
			if err != nil || len(offset) != len(got) {
				t.Errorf("offset list: %d rows, err %v", len(offset), err)
			}
		}
	}

	// Translation subquery sort with NULL names (no en-US translation)
	catNames := []string{"x", "y", "x", "", "z", "", "y"}
	for i, n := range catNames {
		id := seedCategory(t, db, fmt.Sprintf("KS%d", i))
		if n != "" {
			mustExec(t, db, `INSERT INTO category_translations (id, category_id, lang_code, category_name) VALUES (?, ?, 'en-US', ?)`, newID(), id, n)
		}
	}
	cats := NewCategoryRepository(db)
	search := "KS"
	for _, order := range []domain.SortOrder{domain.SortOrderAsc, domain.SortOrderDesc} {
		got := walkCursor(t, limit, func(cursor string) ([]string, error) {
			rows, err := cats.GetCategoriesCursor(ctx, domain.CategoryParams{
				SearchQuery: &search,
				Sort:        &domain.CategorySortOptions{Field: domain.CategorySortByCategoryName, Order: order},
				Pagination:  &domain.PaginationOptions{Limit: limit, Cursor: cursor},
			}, "en-US")
			ids := make([]string, len(rows))
			for i, c := range rows {
				ids[i] = c.ID
			}
			return ids, err
		})
		var want []string
		db.Raw(fmt.Sprintf(`SELECT c.id FROM categories c WHERE c.category_code LIKE 'KS%%' ORDER BY (SELECT category_name FROM category_translations WHERE category_id = c.id AND lang_code = 'en-US') %s NULLS LAST, c.id DESC`, sortDirection(order))).Scan(&want)
		assertSameOrder(t, "categories name "+string(order), got, want)
	}

	// Deleted cursor row → fall back to id < cursor so infinite scroll doesn't stop early.
	// * newID() is newer than every seeded row, so the fallback returns a full page.
	rows, err := assets.GetAssetsCursor(ctx, domain.AssetParams{
		Sort:       &domain.AssetSortOptions{Field: domain.AssetSortByAssetName},
		Pagination: &domain.PaginationOptions{Limit: limit, Cursor: newID()},
	}, "en-US")
	if err != nil || len(rows) != limit {
		t.Errorf("unknown cursor: %d rows, err %v, want %d", len(rows), err, limit)
	}
}

// Every Get*Cursor must produce valid SQL with sortBy + cursor.
func TestAllCursorQueriesWithSort(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	user := seedUser(t, db)
	cat := seedCategory(t, db, "C1")
	loc := seedLocation(t, db)
	asset := seedAsset(t, db, cat, "a", nil, &loc, nil)
	ids := map[string]string{}
	for _, tbl := range []string{"notifications", "issue_reports", "scan_logs", "asset_movements", "maintenance_records", "maintenance_schedules"} {
		ids[tbl] = newID()
	}
	mustExec(t, db, `INSERT INTO notifications (id, user_id, type) VALUES (?, ?, 'ISSUE')`, ids["notifications"], user)
	mustExec(t, db, `INSERT INTO issue_reports (id, asset_id, reported_by, issue_type) VALUES (?, ?, ?, 'x')`, ids["issue_reports"], asset, user)
	mustExec(t, db, `INSERT INTO scan_logs (id, scanned_value, scan_method, scanned_by, scan_result) VALUES (?, 'v', 'MANUAL_INPUT', ?, 'Success')`, ids["scan_logs"], user)
	mustExec(t, db, `INSERT INTO asset_movements (id, asset_id, movement_date, moved_by) VALUES (?, ?, NOW(), ?)`, ids["asset_movements"], asset, user)
	mustExec(t, db, `INSERT INTO maintenance_records (id, asset_id, maintenance_date) VALUES (?, ?, NOW())`, ids["maintenance_records"], asset)
	mustExec(t, db, `INSERT INTO maintenance_schedules (id, asset_id, maintenance_type, next_scheduled_date, created_by) VALUES (?, ?, 'Preventive', NOW(), ?)`, ids["maintenance_schedules"], asset, user)
	pg := func(c string) *domain.PaginationOptions { return &domain.PaginationOptions{Limit: 5, Cursor: c} }
	asc := domain.SortOrderAsc
	search := "zz"

	checks := map[string]error{}
	_, checks["users"] = NewUserRepository(db).GetUsersCursor(ctx, domain.UserParams{Sort: &domain.UserSortOptions{Field: domain.UserSortByEmployeeID, Order: asc}, Pagination: pg(user)})
	_, checks["locations"] = NewLocationRepository(db).GetLocationsCursor(ctx, domain.LocationParams{SearchQuery: &search, Sort: &domain.LocationSortOptions{Field: domain.LocationSortByLocationName, Order: asc}, Pagination: pg(loc)}, "id-ID")
	_, checks["locations building"] = NewLocationRepository(db).GetLocationsCursor(ctx, domain.LocationParams{Sort: &domain.LocationSortOptions{Field: domain.LocationSortByBuilding}, Pagination: pg(loc)}, "en-US")
	_, checks["notifications"] = NewNotificationRepository(db).GetNotificationsCursor(ctx, domain.NotificationParams{SearchQuery: &search, Sort: &domain.NotificationSortOptions{Field: domain.NotificationSortByTitle, Order: asc}, Pagination: pg(ids["notifications"])}, "en-US")
	_, checks["issue reports"] = NewIssueReportRepository(db).GetIssueReportsCursor(ctx, domain.IssueReportParams{SearchQuery: &search, Sort: &domain.IssueReportSortOptions{Field: domain.IssueReportSortByCreatedAt}, Pagination: pg(ids["issue_reports"])}, "en-US")
	_, checks["scan logs"] = NewScanLogRepository(db).GetScanLogsCursor(ctx, domain.ScanLogParams{Sort: &domain.ScanLogSortOptions{Field: domain.ScanLogSortByScanResult}, Pagination: pg(ids["scan_logs"])})
	_, checks["movements"] = NewAssetMovementRepository(db).GetAssetMovementsCursor(ctx, domain.AssetMovementParams{SearchQuery: &search, Sort: &domain.AssetMovementSortOptions{Field: domain.AssetMovementSortByMovementDate}, Pagination: pg(ids["asset_movements"])}, "en-US")
	_, checks["records"] = NewMaintenanceRecordRepository(db).GetRecordsCursor(ctx, domain.MaintenanceRecordParams{SearchQuery: &search, Sort: &domain.MaintenanceRecordSortOptions{Field: domain.MaintenanceRecordSortByActualCost}, Pagination: pg(ids["maintenance_records"])}, "en-US")
	_, checks["schedules"] = NewMaintenanceScheduleRepository(db).GetSchedulesCursor(ctx, domain.MaintenanceScheduleParams{SearchQuery: &search, Sort: &domain.MaintenanceScheduleSortOptions{Field: domain.MaintenanceScheduleSortByState}, Pagination: pg(ids["maintenance_schedules"])}, "en-US")
	for name, err := range checks {
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// *==================== Item 5: scan logs by asset/user honour offset ====================

func TestScanLogsByUserAndAssetOffset(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	user := seedUser(t, db)
	asset := seedAsset(t, db, seedCategory(t, db, "C1"), "a", nil, nil, nil)
	base := time.Now().UTC()
	for i := 0; i < 6; i++ {
		mustExec(t, db, `INSERT INTO scan_logs (id, asset_id, scanned_value, scan_method, scanned_by, scan_timestamp, scan_result) VALUES (?, ?, 'v', 'MANUAL_INPUT', ?, ?, 'Success')`,
			newID(), asset, user, base.Add(time.Duration(i)*time.Minute))
	}
	var want []string
	db.Raw(`SELECT id FROM scan_logs ORDER BY scan_timestamp DESC, id DESC OFFSET 2 LIMIT 2`).Scan(&want)

	repo := NewScanLogRepository(db)
	params := domain.ScanLogParams{Pagination: &domain.PaginationOptions{Limit: 2, Offset: 2}}
	byUser, err := repo.GetScanLogsByUserId(ctx, user, params)
	if err != nil {
		t.Fatal(err)
	}
	byAsset, err := repo.GetScanLogsByAssetId(ctx, asset, params)
	if err != nil {
		t.Fatal(err)
	}
	for name, rows := range map[string][]domain.ScanLog{"user": byUser, "asset": byAsset} {
		got := make([]string, len(rows))
		for i, r := range rows {
			got[i] = r.ID
		}
		assertSameOrder(t, "scan logs by "+name, got, want)
	}
}

// *==================== Items 6, 7, 8, 12: issue reports ====================

func TestIssueReportSortStatusTranslationsAndNotFound(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	repo := NewIssueReportRepository(db)
	user := seedUser(t, db)
	asset := seedAsset(t, db, seedCategory(t, db, "C1"), "a", nil, nil, nil)
	report, err := repo.CreateIssueReport(ctx, &domain.IssueReport{AssetID: asset, ReportedBy: user, IssueType: "x",
		Priority: domain.PriorityHigh, Status: domain.IssueStatusOpen,
		Translations: []domain.IssueReportTranslation{{LangCode: "en-US", Title: "t"}}})
	if err != nil {
		t.Fatal(err)
	}

	// 6: createdAt/updatedAt sort no longer hits non-existent columns
	for _, f := range []domain.IssueReportSortField{domain.IssueReportSortByCreatedAt, domain.IssueReportSortByUpdatedAt} {
		if _, err := repo.GetIssueReportsPaginated(ctx, domain.IssueReportParams{Sort: &domain.IssueReportSortOptions{Field: f}}, "en-US"); err != nil {
			t.Errorf("sort %s: %v", f, err)
		}
	}

	// 7: status transitions
	set := func(s domain.IssueStatus, by *string) domain.IssueReport {
		t.Helper()
		r, err := repo.UpdateIssueReport(ctx, report.ID, &domain.UpdateIssueReportPayload{Status: &s, ResolvedBy: by})
		if err != nil {
			t.Fatalf("set %s: %v", s, err)
		}
		return r
	}
	resolved := set(domain.IssueStatusResolved, &user)
	if resolved.ResolvedDate == nil || resolved.ResolvedBy == nil {
		t.Fatalf("resolved: date=%v by=%v", resolved.ResolvedDate, resolved.ResolvedBy)
	}
	closed := set(domain.IssueStatusClosed, nil)
	if closed.ResolvedDate == nil || !closed.ResolvedDate.Equal(*resolved.ResolvedDate) || closed.ResolvedBy == nil {
		t.Fatalf("closed lost resolution: date=%v by=%v", closed.ResolvedDate, closed.ResolvedBy)
	}
	again := set(domain.IssueStatusResolved, nil)
	if again.ResolvedDate == nil || !again.ResolvedDate.Equal(*resolved.ResolvedDate) {
		t.Fatalf("re-resolve overwrote date: %v vs %v", again.ResolvedDate, resolved.ResolvedDate)
	}
	reopened := set(domain.IssueStatusOpen, nil)
	if reopened.ResolvedDate != nil || reopened.ResolvedBy != nil {
		t.Fatalf("reopen kept resolution: date=%v by=%v", reopened.ResolvedDate, reopened.ResolvedBy)
	}

	// 8: auto-translations use report_id and are idempotent
	tr := []domain.IssueReportTranslation{{LangCode: "ja-JP", Title: "jt"}}
	for i := 0; i < 2; i++ {
		if err := repo.AddIssueReportTranslations(ctx, report.ID, tr); err != nil {
			t.Fatalf("add translations: %v", err)
		}
	}
	var n int64
	db.Raw(`SELECT COUNT(*) FROM issue_report_translations WHERE report_id = ? AND lang_code = 'ja-JP'`, report.ID).Scan(&n)
	if n != 1 {
		t.Fatalf("ja-JP translations = %d", n)
	}

	// 12: missing ids → 404
	if _, err := repo.UpdateIssueReport(ctx, newID(), &domain.UpdateIssueReportPayload{}); errCode(err) != 404 {
		t.Errorf("update missing: want 404, got %v", err)
	}
	if err := repo.DeleteIssueReport(ctx, newID()); errCode(err) != 404 {
		t.Errorf("delete missing: want 404, got %v", err)
	}
}

// *==================== Item 9: per-language translation upsert ====================

func TestScheduleAndRecordTranslationUpsertKeepsOtherLanguages(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	user := seedUser(t, db)
	asset := seedAsset(t, db, seedCategory(t, db, "C1"), "a", nil, nil, nil)
	sched := newID()
	mustExec(t, db, `INSERT INTO maintenance_schedules (id, asset_id, maintenance_type, next_scheduled_date, created_by) VALUES (?, ?, 'Preventive', NOW(), ?)`, sched, asset, user)
	rec := newID()
	mustExec(t, db, `INSERT INTO maintenance_records (id, asset_id, maintenance_date) VALUES (?, ?, NOW())`, rec, asset)
	for _, lang := range []string{"en-US", "id-ID"} {
		mustExec(t, db, `INSERT INTO maintenance_schedule_translations (id, schedule_id, lang_code, title) VALUES (?, ?, ?, ?)`, newID(), sched, lang, "s-"+lang)
		mustExec(t, db, `INSERT INTO maintenance_record_translations (id, record_id, lang_code, title) VALUES (?, ?, ?, ?)`, newID(), rec, lang, "r-"+lang)
	}

	if _, err := NewMaintenanceScheduleRepository(db).UpdateSchedule(ctx, sched, &domain.UpdateMaintenanceSchedulePayload{
		Translations: []domain.UpdateMaintenanceScheduleTranslationPayload{
			{LangCode: "en-US", Description: ptr("d")},
			{LangCode: "ja-JP", Title: ptr("s-ja")},
		}}); err != nil {
		t.Fatal(err)
	}
	if _, err := NewMaintenanceRecordRepository(db).UpdateRecord(ctx, rec, &domain.UpdateMaintenanceRecordPayload{
		Translations: []domain.UpdateMaintenanceRecordTranslationPayload{
			{LangCode: "en-US", Notes: ptr("n")},
			{LangCode: "ja-JP", Title: ptr("r-ja")},
		}}); err != nil {
		t.Fatal(err)
	}

	for _, q := range []struct{ table, fk, id, prefix string }{
		{"maintenance_schedule_translations", "schedule_id", sched, "s-"},
		{"maintenance_record_translations", "record_id", rec, "r-"},
	} {
		var rows []struct{ LangCode, Title string }
		db.Raw(fmt.Sprintf(`SELECT lang_code, title FROM %s WHERE %s = ? ORDER BY lang_code`, q.table, q.fk), q.id).Scan(&rows)
		got := fmt.Sprint(rows)
		want := fmt.Sprint([]struct{ LangCode, Title string }{{"en-US", q.prefix + "en-US"}, {"id-ID", q.prefix + "id-ID"}, {"ja-JP", q.prefix + "ja"}})
		if got != want {
			t.Errorf("%s: got %s want %s", q.table, got, want)
		}
	}
}

// *==================== Item 11: statistics ====================

func TestStatisticsOnEmptyTables(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	checks := map[string]error{}
	_, checks["asset"] = NewAssetRepository(db).GetAssetStatistics(ctx)
	_, checks["category"] = NewCategoryRepository(db).GetCategoryStatistics(ctx)
	_, checks["location"] = NewLocationRepository(db).GetLocationStatistics(ctx)
	_, checks["user"] = NewUserRepository(db).GetUserStatistics(ctx)
	_, checks["issue"] = NewIssueReportRepository(db).GetIssueReportStatistics(ctx)
	_, checks["scan"] = NewScanLogRepository(db).GetScanLogStatistics(ctx)
	_, checks["notification"] = NewNotificationRepository(db).GetNotificationStatistics(ctx)
	_, checks["movement"] = NewAssetMovementRepository(db).GetAssetMovementStatistics(ctx)
	_, checks["schedule"] = NewMaintenanceScheduleRepository(db).GetMaintenanceScheduleStatistics(ctx)
	_, checks["record"] = NewMaintenanceRecordRepository(db).GetMaintenanceRecordStatistics(ctx)
	for name, err := range checks {
		if err != nil {
			t.Errorf("%s statistics on empty tables: %v", name, err)
		}
	}
}

func TestStatisticsValues(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	user := seedUser(t, db)
	cat := seedCategory(t, db, "C1")
	mustExec(t, db, `INSERT INTO category_translations (id, category_id, lang_code, category_name) VALUES (?, ?, 'en-US', 'Laptops')`, newID(), cat)
	asset := seedAsset(t, db, cat, "a", nil, nil, nil)

	// 11b: interval conversion, translation join without duplicates, distinct assets
	type sched struct {
		value int
		unit  string
	}
	for i, s := range []sched{{30, "Days"}, {1, "Years"}, {2, "Months"}} {
		id := newID()
		mustExec(t, db, `INSERT INTO maintenance_schedules (id, asset_id, maintenance_type, is_recurring, interval_value, interval_unit, next_scheduled_date, created_by)
			VALUES (?, ?, 'Preventive', TRUE, ?, ?, NOW() + (? || ' days')::interval, ?)`, id, asset, s.value, s.unit, fmt.Sprint(i+1), user)
		for _, lang := range []string{"en-US", "id-ID"} {
			mustExec(t, db, `INSERT INTO maintenance_schedule_translations (id, schedule_id, lang_code, title) VALUES (?, ?, ?, ?)`, newID(), id, lang, lang)
		}
	}
	ms, err := NewMaintenanceScheduleRepository(db).GetMaintenanceScheduleStatistics(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := ms.Summary.AverageScheduleFrequency; got < 4.99 || got > 5.01 { // (1 + 12 + 2) / 3
		t.Errorf("average frequency = %v, want 5", got)
	}
	if len(ms.UpcomingSchedule) != 3 || ms.UpcomingSchedule[0].Title != "en-US" {
		t.Errorf("upcoming = %+v", ms.UpcomingSchedule)
	}
	if ms.Summary.AssetsWithScheduledMaintenance != 1 {
		t.Errorf("assets with maintenance = %d, want 1", ms.Summary.AssetsWithScheduledMaintenance)
	}
	if fmt.Sprint(ms.FrequencyTrends) != "[{1 1} {2 1} {12 1}]" {
		t.Errorf("frequency trends = %v", ms.FrequencyTrends)
	}

	// 11c: en-US category names
	as, err := NewAssetRepository(db).GetAssetStatistics(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(as.ByCategory) != 1 || as.ByCategory[0].CategoryName != "Laptops" {
		t.Errorf("by category = %+v", as.ByCategory)
	}

	// 11d: fractional days
	mustExec(t, db, `INSERT INTO issue_reports (id, asset_id, reported_by, issue_type, reported_date, resolved_date, status) VALUES (?, ?, ?, 'x', NOW() - interval '36 hours', NOW(), 'Resolved')`, newID(), asset, user)
	is, err := NewIssueReportRepository(db).GetIssueReportStatistics(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := is.Summary.AverageResolutionTime; got < 1.49 || got > 1.51 {
		t.Errorf("average resolution days = %v, want 1.5", got)
	}
}

// *==================== Items 10, 12, 13, 14, 17: misc ====================

func TestDeleteMissingReturnsNotFound(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	checks := map[string]error{
		"asset":        NewAssetRepository(db).DeleteAsset(ctx, newID()),
		"user":         NewUserRepository(db).DeleteUser(ctx, newID()),
		"category":     NewCategoryRepository(db).DeleteCategory(ctx, newID()),
		"location":     NewLocationRepository(db).DeleteLocation(ctx, newID()),
		"notification": NewNotificationRepository(db).DeleteNotification(ctx, newID()),
		"scan log":     NewScanLogRepository(db).DeleteScanLog(ctx, newID()),
		"schedule":     NewMaintenanceScheduleRepository(db).DeleteSchedule(ctx, newID()),
		"record":       NewMaintenanceRecordRepository(db).DeleteRecord(ctx, newID()),
	}
	for name, err := range checks {
		if errCode(err) != 404 {
			t.Errorf("%s: want 404, got %v", name, err)
		}
	}
}

func TestExportRowCap(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	user := seedUser(t, db)
	mustExec(t, db, `INSERT INTO scan_logs (id, scanned_value, scan_method, scanned_by, scan_result)
		SELECT lpad(g::text, 26, '0'), 'EXP', 'MANUAL_INPUT', ?, 'Success' FROM generate_series(1, ?) g`, user, MaxExportRows+1)
	repo := NewScanLogRepository(db)
	if _, err := repo.GetScanLogsForExport(ctx, domain.ScanLogParams{}); errCode(err) != 400 {
		t.Fatalf("over cap: want 400, got %v", err)
	}
	mustExec(t, db, `DELETE FROM scan_logs WHERE id = lpad('1', 26, '0')`)
	rows, err := repo.GetScanLogsForExport(ctx, domain.ScanLogParams{})
	if err != nil || len(rows) != MaxExportRows {
		t.Fatalf("at cap: %d rows, err %v", len(rows), err)
	}
}

func TestAssetTagSuggestionNumericOrder(t *testing.T) {
	db := newTestDB(t)
	cat := seedCategory(t, db, "C1")
	for _, tag := range []string{"LAP-99999", "LAP-100000", "LAP-00001"} {
		mustExec(t, db, `INSERT INTO assets (id, asset_tag, asset_name, category_id) VALUES (?, ?, 'a', ?)`, newID(), tag, cat)
	}
	got, err := NewAssetRepository(db).GetLastAssetTagByCategory(context.Background(), cat)
	if err != nil || got != "LAP-100000" {
		t.Fatalf("last tag = %q, err %v", got, err)
	}
}

func TestAssetImagesScopedOperations(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	repo := NewAssetRepository(db)
	cat := seedCategory(t, db, "C1")
	a1 := seedAsset(t, db, cat, "a", nil, nil, nil)
	a2 := seedAsset(t, db, cat, "b", nil, nil, nil)
	attached, candidate, template := newID(), newID(), newID()
	for _, id := range []string{attached, candidate, template} {
		mustExec(t, db, `INSERT INTO images (id, image_url) VALUES (?, 'u')`, id)
	}
	ai := newID()
	mustExec(t, db, `INSERT INTO asset_images (id, asset_id, image_id) VALUES (?, ?, ?)`, ai, a1, attached)

	deleted, err := repo.DeleteUnusedImagesByIDs(ctx, []string{attached, candidate})
	if err != nil || len(deleted) != 1 || deleted[0].ID != candidate {
		t.Fatalf("deleted = %v, err %v", deleted, err)
	}
	var left int64
	db.Raw(`SELECT COUNT(*) FROM images WHERE id IN ?`, []string{attached, template}).Scan(&left)
	if left != 2 {
		t.Fatalf("attached/template images remaining = %d, want 2", left)
	}

	if err := repo.UpdateAssetImagePrimary(ctx, a2, ai); errCode(err) != 404 {
		t.Fatalf("primary on other asset: want 404, got %v", err)
	}
	if err := repo.UpdateAssetImagePrimary(ctx, a1, ai); err != nil {
		t.Fatal(err)
	}

	imageID, err := repo.DetachImageFromAsset(ctx, ai)
	if err != nil || imageID != attached {
		t.Fatalf("detach returned %q, err %v", imageID, err)
	}
	if _, err := repo.DetachImageFromAsset(ctx, ai); errCode(err) != 404 {
		t.Fatalf("second detach: want 404, got %v", err)
	}
}

func TestAssetWithNullDataMatrixURL(t *testing.T) {
	db := newTestDB(t)
	asset := seedAsset(t, db, seedCategory(t, db, "C1"), "a", nil, nil, nil)
	got, err := NewAssetRepository(db).GetAssetById(context.Background(), asset)
	if err != nil || got.DataMatrixImageUrl != "" {
		t.Fatalf("asset = %+v, err %v", got.DataMatrixImageUrl, err)
	}
}
