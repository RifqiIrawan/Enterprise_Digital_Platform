package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/enterprise-digital-platform/sales-service/internal/model"
)

type updateSalesOrderRequest struct {
	CustomerID string      `json:"customer_id"`
	OrderDate  string      `json:"order_date"`
	Lines      []lineInput `json:"lines"`
}

// updateSalesOrder mengubah sales order yang MASIH DRAFT. Begitu di-confirm,
// order dipakai tahap berikutnya (stok keluar, invoice), jadi isinya terkunci.
// Pajak tidak ikut diubah: sales order hasil konversi quotation membawa pajak
// dari quotation-nya, dan total dihitung ulang dari subtotal baru + pajak itu.
func (h *Handler) updateSalesOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateSalesOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Payload tidak valid")
		return
	}
	if req.CustomerID == "" || req.OrderDate == "" || len(req.Lines) == 0 {
		writeError(w, http.StatusBadRequest, "customer_id, order_date, dan minimal 1 baris wajib diisi")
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

	var so model.SalesOrder
	err = scanSalesOrder(tx.QueryRow(ctx, `
		UPDATE sales_orders
		SET customer_id = $1, order_date = $2, subtotal_amount = $3, total_amount = $3 + tax_amount, updated_at = now()
		WHERE id = $4 AND status = 'DRAFT'
		RETURNING `+salesOrderColumns, req.CustomerID, orderDate, subtotal, id), &so)
	if err == pgx.ErrNoRows {
		writeError(w, http.StatusConflict, "Sales order tidak ditemukan atau sudah tidak berstatus DRAFT")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal memperbarui sales order")
		return
	}

	if _, err := tx.Exec(ctx, `DELETE FROM sales_order_lines WHERE sales_order_id = $1`, so.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal mengganti baris sales order")
		return
	}
	lines := make([]model.SalesOrderLine, 0, len(req.Lines))
	for i, l := range req.Lines {
		var line model.SalesOrderLine
		err := tx.QueryRow(ctx, `
			INSERT INTO sales_order_lines (sales_order_id, line_number, product_name, description, quantity, unit_price, amount)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, sales_order_id, line_number, product_name, description, quantity, unit_price, amount`,
			so.ID, i+1, l.ProductName, l.Description, l.Quantity, l.UnitPrice, l.Quantity*l.UnitPrice,
		).Scan(&line.ID, &line.SalesOrderID, &line.LineNumber, &line.ProductName, &line.Description, &line.Quantity, &line.UnitPrice, &line.Amount)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Gagal menyimpan baris sales order")
			return
		}
		lines = append(lines, line)
	}
	if err := tx.Commit(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal menyimpan sales order")
		return
	}

	h.events.Publish("sales.order.updated", newAuditEvent("sales.order.updated", actorFromHeader(r), &so.CompanyID, "update", "sales_order", so.ID, so))
	writeJSON(w, http.StatusOK, salesOrderWithLines{SalesOrder: so, Lines: lines})
}
