package postgresql

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Rizz404/inventory-api/domain"
	"gorm.io/gorm"
)

func sortDirection(order domain.SortOrder) string {
	if order == domain.SortOrderAsc {
		return "ASC"
	}
	return "DESC"
}

// applyCursor pages after cursorID. Without expr it keeps the plain idCol < cursor (id DESC order).
// With expr it does keyset paging that matches ORDER BY expr dir NULLS LAST, idCol DESC, so the
// cursor stays the plain ID of the last item. expr must come from a whitelisted sort mapper.
// The bool result is always true; it is kept so callers' empty-page branch stays valid.
func applyCursor(db, lookup *gorm.DB, from, idCol, expr, dir, cursor string) (*gorm.DB, bool, error) {
	if expr == "" {
		return db.Where(idCol+" < ?", cursor), true, nil
	}

	var v any
	err := lookup.Raw(fmt.Sprintf("SELECT %s FROM %s WHERE %s = ?", expr, from, idCol), cursor).Row().Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		// * shortcut: cursor row was deleted between pages; fall back to the pre-keyset id filter so
		// * infinite scroll keeps going (may skip/repeat a few rows). Upgrade: encode the sort value in the cursor.
		return db.Where(idCol+" < ?", cursor), true, nil
	}
	if err != nil {
		return db, false, err
	}

	if v == nil {
		return db.Where(fmt.Sprintf("(%s IS NULL AND %s < ?)", expr, idCol), cursor), true, nil
	}

	op := "<"
	if dir == "ASC" {
		op = ">"
	}
	return db.Where(fmt.Sprintf("(%s %s ? OR %s IS NULL OR (%s = ? AND %s < ?))", expr, op, expr, expr, idCol), v, v, cursor), true, nil
}
