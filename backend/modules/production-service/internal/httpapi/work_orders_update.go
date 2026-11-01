package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/enterprise-digital-platform/production-service/internal/model"
)

type updateWorkOrderRequest struct {
	BOMID            string  `json:"bom_id"`
	WarehouseID      string  `json:"warehouse_id"`
	QuantityPlanned  float64 `json:"quantity_planned"`
	PlannedStartDate string  `json:"planned_start_date"`
	PlannedEndDate   string  `json:"planned_end_date"`
	Notes            string  `json:"notes"`
}

// updateWorkOrder mengubah work order yang MASIH DRAFT. Kebutuhan komponen
// di-snapshot ULANG dari BOM yang dipilih (BOM-nya sendiri boleh diganti),
// dengan aturan yang sama persis dengan createWorkOrder -- termasuk kelipatan
// batch untuk BOM formula. Setelah start, work order sudah mengambil stok dan
// punya production run, jadi isinya terkunci. Nomor WO tidak berubah.
func (h *Handler) updateWorkOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateWorkOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Payload tidak valid")
		return
	}
	if req.BOMID == "" || req.WarehouseID == "" || req.PlannedStartDate == "" || req.QuantityPlanned <= 0 {
		writeError(w, http.StatusBadRequest, "bom_id, warehouse_id, planned_start_date, dan quantity_planned > 0 wajib diisi")
		return
	}
	plannedStart, err := time.Parse("2006-01-02", req.PlannedStartDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "planned_start_date harus format YYYY-MM-DD")
		return
	}
	var plannedEnd *time.Time
	if req.PlannedEndDate != "" {
		parsed, err := time.Parse("2006-01-02", req.PlannedEndDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "planned_end_date harus format YYYY-MM-DD")
			return
		}
		plannedEnd = &parsed
	}

	ctx := r.Context()
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal memulai transaksi")
		return
	}
	defer tx.Rollback(ctx)

	var bom model.BillOfMaterial
	err = scanBOM(tx.QueryRow(ctx, `SELECT `+bomColumns+` FROM bill_of_materials WHERE id = $1`, req.BOMID), &bom)
	if err == pgx.ErrNoRows {
		writeError(w, http.StatusNotFound, "BOM tidak ditemukan")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal memuat BOM")
		return
	}
	if !bom.IsActive {
		writeError(w, http.StatusConflict, "BOM ini sudah nonaktif")
		return
	}
	batchCount, msg := batchPlan(bom, req.QuantityPlanned)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	bomLines, err := h.fetchBOMLines(ctx, bom.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal memuat komponen BOM")
		return
	}
	if len(bomLines) == 0 {
		writeError(w, http.StatusConflict, "BOM ini belum punya komponen")
		return
	}

	// Kondisi DRAFT ada di UPDATE itu sendiri, dan BOM harus milik company yang
	// sama dengan work order-nya.
	var wo model.WorkOrder
	err = scanWorkOrder(tx.QueryRow(ctx, `
		UPDATE work_orders
		SET bom_id = $1, product_id = $2, warehouse_id = $3, quantity_planned = $4, batch_count = $5,
		    planned_start_date = $6, planned_end_date = $7, notes = $8, updated_at = now()
		WHERE id = $9 AND status = 'DRAFT' AND company_id = $10
		RETURNING `+workOrderColumns,
		bom.ID, bom.ProductID, req.WarehouseID, req.QuantityPlanned, batchCount, plannedStart, plannedEnd, req.Notes, id, bom.CompanyID,
	), &wo)
	if err == pgx.ErrNoRows {
		writeError(w, http.StatusConflict, "Work order tidak ditemukan atau sudah tidak berstatus DRAFT")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal memperbarui work order")
		return
	}

	if _, err := tx.Exec(ctx, `DELETE FROM work_order_lines WHERE work_order_id = $1`, wo.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal mengganti baris kebutuhan komponen")
		return
	}
	lines, err := insertWorkOrderLines(ctx, tx, wo.ID, bom, bomLines, req.QuantityPlanned, batchCount)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal menyimpan baris kebutuhan komponen")
		return
	}
	if err := tx.Commit(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal menyimpan work order")
		return
	}

	h.events.Publish("production.work_order.updated", newAuditEvent("production.work_order.updated", actorFromHeader(r), &wo.CompanyID, "update", "work_order", wo.ID, wo))
	writeJSON(w, http.StatusOK, workOrderWithLines{WorkOrder: wo, Lines: lines})
}
