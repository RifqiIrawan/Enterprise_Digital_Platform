package httpapi

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

// nextSequence generates a period-scoped sequential document number
// (e.g. "LEAD-202607-0001"), same idiom as sales-service's nextSequence
// (backend/modules/sales-service/internal/httpapi/quotations.go) -- copied
// per-module rather than imported, matching this codebase's convention of no
// cross-module Go imports (each service is a fully independent module).
func nextSequence(ctx context.Context, tx pgx.Tx, companyID, table, column, prefix, period string) (string, error) {
	// Kunci per (company, tabel, kolom, prefix, periode) sampai transaksi selesai:
	// tanpa ini dua pembuat bersamaan membaca hitungan yang sama dan salah satunya
	// gagal di aturan unik nomor dokumen.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, companyID+"|"+table+"|"+column+"|"+prefix+"|"+period); err != nil {
		return "", err
	}
	var count int
	likePattern := prefix + "-" + strings.ReplaceAll(period, "-", "") + "-%"
	query := fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE company_id = $1 AND %s LIKE $2`, table, column)
	if err := tx.QueryRow(ctx, query, companyID, likePattern).Scan(&count); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%s-%04d", prefix, strings.ReplaceAll(period, "-", ""), count+1), nil
}
