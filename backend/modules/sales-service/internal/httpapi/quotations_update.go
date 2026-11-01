package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/enterprise-digital-platform/sales-service/internal/model"
)

type updateQuotationRequest struct {
	CustomerID    string      `json:"customer_id"`
	QuotationDate string      `json:"quotation_date"`
	ValidUntil    *string     `json:"valid_until"`
	TaxAmount     float64     `json:"tax_amount"`
	Notes         string      `json:"notes"`
	Lines         []lineInput `json:"lines"`
}

// updateQuotation mengubah quotation yang MASIH DRAFT. Setelah dikirim ke
// customer isinya sudah menjadi penawaran yang diketahui pihak lain, jadi
// perubahan harus lewat quotation baru, bukan menimpa yang sudah terkirim.
// Nomor quotation tidak berubah walau tanggalnya dipindah ke bulan lain.
func (h *Handler) updateQuotation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateQuotationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Payload tidak valid")
		return
	}
	if req.CustomerID == "" || req.QuotationDate == "" || len(req.Lines) == 0 {
		writeError(w, http.StatusBadRequest, "customer_id, quotation_date, dan minimal 1 baris wajib diisi")
		return
	}
	quotationDate, err := time.Parse("2006-01-02", req.QuotationDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "quotation_date harus format YYYY-MM-DD")
		return
	}
	var validUntil *time.Time
	if req.ValidUntil != nil && *req.ValidUntil != "" {
		d, err := time.Parse("2006-01-02", *req.ValidUntil)
		if err != nil {
			writeError(w, http.StatusBadRequest, "valid_until harus format YYYY-MM-DD")
			return
		}
		validUntil = &d
	}
	var subtotal float64
	for _, l := range req.Lines {
		if strings.TrimSpace(l.ProductName) == "" {
			writeError(w, http.StatusBadRequest, "Setiap baris wajib punya product_name")
			return
		}
		subtotal += l.Quantity * l.UnitPrice
	}

	ctx := r.Context()
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal memulai transaksi")
		return
	}
	defer tx.Rollback(ctx)

	// Kondisi status ada di UPDATE itu sendiri: quotation yang dikirim di
	// antara dua klik tidak bisa lolos pemeriksaan terpisah.
	var q model.Quotation
	err = scanQuotation(tx.QueryRow(ctx, `
		UPDATE quotations
		SET customer_id = $1, quotation_date = $2, valid_until = $3, subtotal_amount = $4,
		    tax_amount = $5, total_amount = $6, notes = $7, updated_at = now()
		WHERE id = $8 AND status = 'DRAFT'
		RETURNING `+quotationColumns,
		req.CustomerID, quotationDate, validUntil, subtotal, req.TaxAmount, subtotal+req.TaxAmount, req.Notes, id), &q)
	if err == pgx.ErrNoRows {
		writeError(w, http.StatusConflict, "Quotation tidak ditemukan atau sudah tidak berstatus DRAFT")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal memperbarui quotation")
		return
	}

	if _, err := tx.Exec(ctx, `DELETE FROM quotation_lines WHERE quotation_id = $1`, q.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal mengganti baris quotation")
		return
	}
	lines := make([]model.QuotationLine, 0, len(req.Lines))
	for i, l := range req.Lines {
		var line model.QuotationLine
		err := tx.QueryRow(ctx, `
			INSERT INTO quotation_lines (quotation_id, line_number, product_name, description, quantity, unit_price, amount)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, quotation_id, line_number, product_name, description, quantity, unit_price, amount`,
			q.ID, i+1, l.ProductName, l.Description, l.Quantity, l.UnitPrice, l.Quantity*l.UnitPrice,
		).Scan(&line.ID, &line.QuotationID, &line.LineNumber, &line.ProductName, &line.Description, &line.Quantity, &line.UnitPrice, &line.Amount)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Gagal menyimpan baris quotation")
			return
		}
		lines = append(lines, line)
	}
	if err := tx.Commit(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal menyimpan quotation")
		return
	}

	h.events.Publish("sales.quotation.updated", newAuditEvent("sales.quotation.updated", actorFromHeader(r), &q.CompanyID, "update", "quotation", q.ID, q))
	writeJSON(w, http.StatusOK, quotationWithLines{Quotation: q, Lines: lines})
}
