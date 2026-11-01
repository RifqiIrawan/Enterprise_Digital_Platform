package httpapi_test

import (
	"net/http"
	"testing"
)

func putJSON(t *testing.T, url string, payload any) apiResponse {
	t.Helper()
	return doRequest(t, http.MethodPut, url, payload, "")
}

func TestUpdatePurchaseOrder_ReplacesLinesAndRecomputesTotal(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	sup := mustSeedSupplier(t, srv, companyID)
	po := mustCreatePurchaseOrderOn(t, srv.URL, companyID, sup.ID)

	resp := putJSON(t, srv.URL+"/purchase-orders/"+po.ID, map[string]any{
		"supplier_id": sup.ID, "order_date": today(),
		"lines": []map[string]any{
			{"product_name": "Bahan A", "quantity": 4, "unit_price": 25},
			{"product_name": "Bahan B", "quantity": 1, "unit_price": 50},
		},
	})
	requireStatus(t, resp, http.StatusOK)
	var got struct {
		SubtotalAmount float64 `json:"subtotal_amount"`
		TotalAmount    float64 `json:"total_amount"`
		PONumber       string  `json:"po_number"`
		Lines          []struct {
			ProductName string `json:"product_name"`
		} `json:"lines"`
	}
	resp.decode(t, &got)
	if got.SubtotalAmount != 150 || got.TotalAmount != 150 {
		t.Errorf("subtotal=%.2f total=%.2f, want 150 / 150", got.SubtotalAmount, got.TotalAmount)
	}
	if got.PONumber != po.PONumber || len(got.Lines) != 2 {
		t.Errorf("po_number %q -> %q, lines=%d (want nomor sama, 2 baris)", po.PONumber, got.PONumber, len(got.Lines))
	}

	var again struct {
		Lines []struct{} `json:"lines"`
	}
	getJSON(t, srv.URL+"/purchase-orders/"+po.ID).decode(t, &again)
	if len(again.Lines) != 2 {
		t.Errorf("GET setelah update: %d baris, want 2 (baris lama tidak boleh menumpuk)", len(again.Lines))
	}
}

func TestUpdatePurchaseOrder_RejectedOnceConfirmed(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	sup := mustSeedSupplier(t, srv, companyID)
	po := mustCreatePurchaseOrderOn(t, srv.URL, companyID, sup.ID)
	mustConfirmPurchaseOrder(t, srv.URL, po.ID)

	resp := putJSON(t, srv.URL+"/purchase-orders/"+po.ID, map[string]any{
		"supplier_id": sup.ID, "order_date": today(),
		"lines": []map[string]any{{"product_name": "X", "quantity": 1, "unit_price": 1}},
	})
	requireStatus(t, resp, http.StatusConflict)

	var after purchaseOrderView
	getJSON(t, srv.URL+"/purchase-orders/"+po.ID).decode(t, &after)
	if after.TotalAmount != po.TotalAmount {
		t.Errorf("total berubah walau ditolak: %.2f -> %.2f", po.TotalAmount, after.TotalAmount)
	}
}

func TestUpdatePurchaseOrder_Validation(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	sup := mustSeedSupplier(t, srv, companyID)
	po := mustCreatePurchaseOrderOn(t, srv.URL, companyID, sup.ID)
	good := []map[string]any{{"product_name": "X", "quantity": 1, "unit_price": 1}}
	cases := map[string]map[string]any{
		"tanpa baris":    {"supplier_id": sup.ID, "order_date": today(), "lines": []map[string]any{}},
		"tanpa supplier": {"order_date": today(), "lines": good},
		"tanggal salah":  {"supplier_id": sup.ID, "order_date": "01-07-2026", "lines": good},
	}
	for name, p := range cases {
		t.Run(name, func(t *testing.T) {
			requireStatus(t, putJSON(t, srv.URL+"/purchase-orders/"+po.ID, p), http.StatusBadRequest)
		})
	}
}
