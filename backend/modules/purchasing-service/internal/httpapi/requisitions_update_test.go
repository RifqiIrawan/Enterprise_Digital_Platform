package httpapi_test

import (
	"net/http"
	"testing"
)

func TestUpdateRequisition_ReplacesLinesAndRecomputesSubtotal(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	pr := mustCreateRequisitionOn(t, srv.URL, companyID) // 4 x 250 = 1000

	resp := putJSON(t, srv.URL+"/requisitions/"+pr.ID, map[string]any{
		"pr_date": today(), "requested_by": "Produksi", "notes": "revisi",
		"lines": []map[string]any{
			{"product_name": "Bahan A", "quantity": 2, "estimated_price": 100},
			{"product_name": "Bahan B", "quantity": 1, "estimated_price": 50},
		},
	})
	requireStatus(t, resp, http.StatusOK)
	var got struct {
		SubtotalAmount float64 `json:"subtotal_amount"`
		PRNumber       string  `json:"pr_number"`
		RequestedBy    string  `json:"requested_by"`
		Lines          []struct {
			ProductName string `json:"product_name"`
		} `json:"lines"`
	}
	resp.decode(t, &got)
	if got.SubtotalAmount != 250 {
		t.Errorf("subtotal = %.2f, want 250", got.SubtotalAmount)
	}
	if got.PRNumber != pr.PRNumber || got.RequestedBy != "Produksi" || len(got.Lines) != 2 {
		t.Errorf("pr_number %q -> %q, requested_by=%q, lines=%d", pr.PRNumber, got.PRNumber, got.RequestedBy, len(got.Lines))
	}

	var again struct {
		Lines []struct{} `json:"lines"`
	}
	getJSON(t, srv.URL+"/requisitions/"+pr.ID).decode(t, &again)
	if len(again.Lines) != 2 {
		t.Errorf("GET setelah update: %d baris, want 2 (baris lama tidak boleh menumpuk)", len(again.Lines))
	}
}

func TestUpdateRequisition_RejectedOnceSubmitted(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	pr := mustCreateRequisitionOn(t, srv.URL, companyID)
	requireStatus(t, postJSON(t, srv.URL+"/requisitions/"+pr.ID+"/submit", nil), http.StatusOK)

	resp := putJSON(t, srv.URL+"/requisitions/"+pr.ID, map[string]any{
		"pr_date": today(),
		"lines":   []map[string]any{{"product_name": "X", "quantity": 1, "estimated_price": 1}},
	})
	requireStatus(t, resp, http.StatusConflict)

	var after requisitionView
	getJSON(t, srv.URL+"/requisitions/"+pr.ID).decode(t, &after)
	if after.SubtotalAmount != pr.SubtotalAmount {
		t.Errorf("subtotal berubah walau ditolak: %.2f -> %.2f", pr.SubtotalAmount, after.SubtotalAmount)
	}
}

func TestUpdateRequisition_Validation(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	pr := mustCreateRequisitionOn(t, srv.URL, companyID)
	good := []map[string]any{{"product_name": "X", "quantity": 1, "estimated_price": 1}}
	cases := map[string]map[string]any{
		"tanpa baris":      {"pr_date": today(), "lines": []map[string]any{}},
		"tanggal salah":    {"pr_date": "01-07-2026", "lines": good},
		"baris tanpa nama": {"pr_date": today(), "lines": []map[string]any{{"product_name": " ", "quantity": 1, "estimated_price": 1}}},
	}
	for name, p := range cases {
		t.Run(name, func(t *testing.T) {
			requireStatus(t, putJSON(t, srv.URL+"/requisitions/"+pr.ID, p), http.StatusBadRequest)
		})
	}
}
