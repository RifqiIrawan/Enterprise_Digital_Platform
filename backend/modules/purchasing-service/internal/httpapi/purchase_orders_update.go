package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/enterprise-digital-platform/purchasing-service/internal/model"
)

type updatePurchaseOrderRequest struct {
	SupplierID string        `json:"supplier_id"`
	OrderDate  string        `json:"order_date"`
	Lines      []poLineInput `json:"lines"`
}

// updatePurchaseOrder mengubah PO yang MASIH DRAFT. Setelah di-confirm PO
// menjadi dasar penerimaan barang dan invoice, jadi isinya terkunci. Pajak
// tidak diubah: PO hasil konversi requisition membawa pajaknya sendiri, dan
// total dihitung ulang dari subtotal baru + pajak itu.
func (h *Handler) updatePurchaseOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updatePurchaseOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Payload tidak valid")
		return
	}
	if req.SupplierID == "" || req.OrderDate == "" || len(req.Lines) == 0 {
		writeError(w, http.StatusBadRequest, "supplier_id, order_date, dan minimal 1 baris wajib diisi")
		return
	}
	orderDate, err := time.Parse("2006-01-02", req.OrderDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "order_date harus format YYYY-MM-DD")
		return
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

	var po model.PurchaseOrder
	err = scanPurchaseOrder(tx.QueryRow(ctx, `
		UPDATE purchase_orders
		SET supplier_id = $1, order_date = $2, subtotal_amount = $3, total_amount = $3 + tax_amount, updated_at = now()
		WHERE id = $4 AND status = 'DRAFT'
		RETURNING `+purchaseOrderColumns, req.SupplierID, orderDate, subtotal, id), &po)
	if err == pgx.ErrNoRows {
		writeError(w, http.StatusConflict, "Purchase order tidak ditemukan atau sudah tidak berstatus DRAFT")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal memperbarui purchase order")
		return
	}

	if _, err := tx.Exec(ctx, `DELETE FROM purchase_order_lines WHERE purchase_order_id = $1`, po.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal mengganti baris purchase order")
		return
	}
	lines := make([]model.PurchaseOrderLine, 0, len(req.Lines))
	for i, l := range req.Lines {
		var line model.PurchaseOrderLine
		err := tx.QueryRow(ctx, `
			INSERT INTO purchase_order_lines (purchase_order_id, line_number, product_name, description, quantity, unit_price, amount)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, purchase_order_id, line_number, product_name, description, quantity, unit_price, amount`,
			po.ID, i+1, l.ProductName, l.Description, l.Quantity, l.UnitPrice, l.Quantity*l.UnitPrice,
		).Scan(&line.ID, &line.PurchaseOrderID, &line.LineNumber, &line.ProductName, &line.Description, &line.Quantity, &line.UnitPrice, &line.Amount)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Gagal menyimpan baris purchase order")
			return
		}
		lines = append(lines, line)
	}
	if err := tx.Commit(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal menyimpan purchase order")
		return
	}

	h.events.Publish("purchasing.order.updated", newAuditEvent("purchasing.order.updated", actorFromHeader(r), &po.CompanyID, "update", "purchase_order", po.ID, po))
	writeJSON(w, http.StatusOK, purchaseOrderWithLines{PurchaseOrder: po, Lines: lines})
}
