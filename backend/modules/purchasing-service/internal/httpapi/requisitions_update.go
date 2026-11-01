package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/enterprise-digital-platform/purchasing-service/internal/model"
)

type updateRequisitionRequest struct {
	RequestedBy string         `json:"requested_by"`
	PRDate      string         `json:"pr_date"`
	Notes       string         `json:"notes"`
	Lines       []reqLineInput `json:"lines"`
}

// updateRequisition mengubah requisition yang MASIH DRAFT. Begitu diajukan
// (SUBMITTED) isinya yang dinilai pemberi persetujuan, jadi tidak boleh
// berubah diam-diam; ubahan setelah itu harus lewat requisition baru. Nomor PR
// tidak berubah walau tanggalnya dipindah ke bulan lain.
func (h *Handler) updateRequisition(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateRequisitionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Payload tidak valid")
		return
	}
	if req.PRDate == "" || len(req.Lines) == 0 {
		writeError(w, http.StatusBadRequest, "pr_date dan minimal 1 baris wajib diisi")
		return
	}
	prDate, err := time.Parse("2006-01-02", req.PRDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "pr_date harus format YYYY-MM-DD")
		return
	}
	var subtotal float64
	for _, l := range req.Lines {
		if strings.TrimSpace(l.ProductName) == "" {
			writeError(w, http.StatusBadRequest, "Setiap baris wajib punya product_name")
			return
		}
		subtotal += l.Quantity * l.EstimatedPrice
	}

	ctx := r.Context()
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal memulai transaksi")
		return
	}
	defer tx.Rollback(ctx)

	var pr model.Requisition
	err = scanRequisition(tx.QueryRow(ctx, `
		UPDATE purchase_requisitions
		SET requested_by = $1, pr_date = $2, subtotal_amount = $3, notes = $4, updated_at = now()
		WHERE id = $5 AND status = 'DRAFT'
		RETURNING `+requisitionColumns, req.RequestedBy, prDate, subtotal, req.Notes, id), &pr)
	if err == pgx.ErrNoRows {
		writeError(w, http.StatusConflict, "Requisition tidak ditemukan atau sudah tidak berstatus DRAFT")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal memperbarui requisition")
		return
	}

	if _, err := tx.Exec(ctx, `DELETE FROM purchase_requisition_lines WHERE requisition_id = $1`, pr.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal mengganti baris requisition")
		return
	}
	lines := make([]model.RequisitionLine, 0, len(req.Lines))
	for i, l := range req.Lines {
		var line model.RequisitionLine
		err := tx.QueryRow(ctx, `
			INSERT INTO purchase_requisition_lines (requisition_id, line_number, product_name, description, quantity, estimated_price, amount)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, requisition_id, line_number, product_name, description, quantity, estimated_price, amount`,
			pr.ID, i+1, l.ProductName, l.Description, l.Quantity, l.EstimatedPrice, l.Quantity*l.EstimatedPrice,
		).Scan(&line.ID, &line.RequisitionID, &line.LineNumber, &line.ProductName, &line.Description, &line.Quantity, &line.EstimatedPrice, &line.Amount)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Gagal menyimpan baris requisition")
			return
		}
		lines = append(lines, line)
	}
	if err := tx.Commit(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal menyimpan requisition")
		return
	}

	h.events.Publish("purchasing.requisition.updated", newAuditEvent("purchasing.requisition.updated", actorFromHeader(r), &pr.CompanyID, "update", "requisition", pr.ID, pr))
	writeJSON(w, http.StatusOK, requisitionWithLines{Requisition: pr, Lines: lines})
}
