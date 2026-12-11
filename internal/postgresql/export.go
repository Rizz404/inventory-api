package postgresql

import (
	"fmt"

	"github.com/Rizz404/inventory-api/domain"
)

// MaxExportRows caps Get*ForExport queries; they fetch MaxExportRows+1 rows to detect overflow.
const MaxExportRows = 10000

func checkExportRows(n int) error {
	if n > MaxExportRows {
		return domain.ErrBadRequest(fmt.Sprintf("export exceeds %d rows; please narrow the filters", MaxExportRows))
	}
	return nil
}
