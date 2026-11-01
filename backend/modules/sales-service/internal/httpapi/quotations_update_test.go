package httpapi_test

import (
	"net/http"
	"testing"
)

func putJSON(t *testing.T, url string, payload any) apiResponse {
	t.Helper()
	return doRequest(t, http.MethodPut, url, payload, "")
}

func TestUpdateQuotation_ReplacesLinesAndRecomputesTotals(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	cust := mustSeedCustomer(t, srv, companyID)
	q := mustCreateQuotationOn(t, srv.URL, companyID, cust.ID, 100) // 2 x 500, pajak 100

	resp := putJSON(t, srv.URL+"/quotations/"+q.ID, map[string]any{
		"customer_id": cust.ID, "quotation_date": today(), "tax_amount": 50, "notes": "revisi",
		"lines": []map[string]any{
			{"product_name": "Jasa A", "quantity": 3, "unit_price": 100},
			{"product_name": "Jasa B", "quantity": 1, "unit_price": 200},
		},
	})
	requireStatus(t, resp, http.StatusOK)

	var got struct {
		quotationView
		Lines []struct {
			ProductName string  `json:"product_name"`
			Amount      float64 `json:"amount"`
		} `json:"lines"`
	}
	resp.decode(t, &got)
	if got.SubtotalAmount != 500 || got.TotalAmount != 550 {
		t.Errorf("subtotal=%.2f total=%.2f, want 500 / 550", got.SubtotalAmount, got.TotalAmount)
	}
	if got.QuotationNumber != q.QuotationNumber {
		t.Errorf("nomor berubah: %s -> %s", q.QuotationNumber, got.QuotationNumber)
	}
	if len(got.Lines) != 2 || got.Lines[0].ProductName != "Jasa A" {
		t.Errorf("lines = %+v, want 2 baris baru", got.Lines)
	}

	// Baris lama benar-benar hilang, bukan menumpuk.
	var again struct {
		Lines []struct{} `json:"lines"`
	}
	getJSON(t, srv.URL+"/quotations/"+q.ID).decode(t, &again)
	if len(again.Lines) != 2 {
		t.Errorf("GET setelah update: %d baris, want 2", len(again.Lines))
	}
}

func TestUpdateQuotation_RejectedOnceSent(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	cust := mustSeedCustomer(t, srv, companyID)
	q := mustCreateQuotationOn(t, srv.URL, companyID, cust.ID, 0)
	requireStatus(t, postJSON(t, srv.URL+"/quotations/"+q.ID+"/send", nil), http.StatusOK)

	resp := putJSON(t, srv.URL+"/quotations/"+q.ID, map[string]any{
		"customer_id": cust.ID, "quotation_date": today(),
		"lines": []map[string]any{{"product_name": "X", "quantity": 1, "unit_price": 1}},
	})
	requireStatus(t, resp, http.StatusConflict)

	var after quotationView
	getJSON(t, srv.URL+"/quotations/"+q.ID).decode(t, &after)
	if after.TotalAmount != q.TotalAmount {
		t.Errorf("total berubah walau ditolak: %.2f -> %.2f", q.TotalAmount, after.TotalAmount)
	}
}

func TestUpdateQuotation_ValidationAndNotFound(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	cust := mustSeedCustomer(t, srv, companyID)
	q := mustCreateQuotationOn(t, srv.URL, companyID, cust.ID, 0)
	good := []map[string]any{{"product_name": "X", "quantity": 1, "unit_price": 1}}

	cases := map[string]map[string]any{
		"tanpa baris":      {"customer_id": cust.ID, "quotation_date": today(), "lines": []map[string]any{}},
		"tanpa customer":   {"quotation_date": today(), "lines": good},
		"tanggal salah":    {"customer_id": cust.ID, "quotation_date": "01-07-2026", "lines": good},
		"baris tanpa nama": {"customer_id": cust.ID, "quotation_date": today(), "lines": []map[string]any{{"product_name": " ", "quantity": 1, "unit_price": 1}}},
	}
	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			requireStatus(t, putJSON(t, srv.URL+"/quotations/"+q.ID, payload), http.StatusBadRequest)
		})
	}
	t.Run("tidak ada", func(t *testing.T) {
		requireStatus(t, putJSON(t, srv.URL+"/quotations/00000000-0000-0000-0000-000000000000", map[string]any{
			"customer_id": cust.ID, "quotation_date": today(), "lines": good,
		}), http.StatusConflict)
	})
}
