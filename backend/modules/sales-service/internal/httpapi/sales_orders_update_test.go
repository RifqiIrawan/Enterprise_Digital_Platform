package httpapi_test

import (
	"net/http"
	"testing"
)

func TestUpdateSalesOrder_ReplacesLinesAndRecomputesTotal(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	cust := mustSeedCustomer(t, srv, companyID)
	so := mustCreateSalesOrderOn(t, srv.URL, companyID, cust.ID)

	resp := putJSON(t, srv.URL+"/sales-orders/"+so.ID, map[string]any{
		"customer_id": cust.ID, "order_date": today(),
		"lines": []map[string]any{
			{"product_name": "Barang A", "quantity": 4, "unit_price": 25},
			{"product_name": "Barang B", "quantity": 1, "unit_price": 50},
		},
	})
	requireStatus(t, resp, http.StatusOK)
	var got struct {
		SubtotalAmount float64 `json:"subtotal_amount"`
		TotalAmount    float64 `json:"total_amount"`
		SONumber       string  `json:"so_number"`
		Lines          []struct {
			ProductName string `json:"product_name"`
		} `json:"lines"`
	}
	resp.decode(t, &got)
	if got.SubtotalAmount != 150 || got.TotalAmount != 150 {
		t.Errorf("subtotal=%.2f total=%.2f, want 150 / 150", got.SubtotalAmount, got.TotalAmount)
	}
	if got.SONumber != so.SONumber || len(got.Lines) != 2 {
		t.Errorf("so_number %q -> %q, lines=%d (want nomor sama, 2 baris)", so.SONumber, got.SONumber, len(got.Lines))
	}
}

func TestUpdateSalesOrder_RejectedOnceConfirmed(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	cust := mustSeedCustomer(t, srv, companyID)
	so := mustCreateSalesOrderOn(t, srv.URL, companyID, cust.ID)
	requireStatus(t, postJSON(t, srv.URL+"/sales-orders/"+so.ID+"/confirm", nil), http.StatusOK)

	resp := putJSON(t, srv.URL+"/sales-orders/"+so.ID, map[string]any{
		"customer_id": cust.ID, "order_date": today(),
		"lines": []map[string]any{{"product_name": "X", "quantity": 1, "unit_price": 1}},
	})
	requireStatus(t, resp, http.StatusConflict)
}

func TestUpdateSalesOrder_Validation(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	cust := mustSeedCustomer(t, srv, companyID)
	so := mustCreateSalesOrderOn(t, srv.URL, companyID, cust.ID)
	good := []map[string]any{{"product_name": "X", "quantity": 1, "unit_price": 1}}
	cases := map[string]map[string]any{
		"tanpa baris":    {"customer_id": cust.ID, "order_date": today(), "lines": []map[string]any{}},
		"tanpa customer": {"order_date": today(), "lines": good},
		"tanggal salah":  {"customer_id": cust.ID, "order_date": "01-07-2026", "lines": good},
	}
	for name, p := range cases {
		t.Run(name, func(t *testing.T) {
			requireStatus(t, putJSON(t, srv.URL+"/sales-orders/"+so.ID, p), http.StatusBadRequest)
		})
	}
}
