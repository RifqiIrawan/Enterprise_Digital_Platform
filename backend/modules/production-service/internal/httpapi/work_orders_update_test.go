package httpapi_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
)

type woLinesView struct {
	WONumber        string  `json:"wo_number"`
	QuantityPlanned float64 `json:"quantity_planned"`
	Lines           []struct {
		ComponentProductID string  `json:"component_product_id"`
		QuantityRequired   float64 `json:"quantity_required"`
	} `json:"lines"`
}

func woPayload(bomID, warehouseID string, qty float64) map[string]any {
	return map[string]any{"bom_id": bomID, "warehouse_id": warehouseID, "quantity_planned": qty, "planned_start_date": today()}
}

func TestUpdateWorkOrder_RescalesComponentLines(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	bom := mustSeedBOM(t, srv, companyID) // 2 komponen per unit
	warehouseID := uuid.NewString()
	wo := mustCreateWorkOrder(t, srv.URL, companyID, bom.ID, warehouseID, 5)

	resp := putJSON(t, srv.URL+"/work-orders/"+wo.ID, woPayload(bom.ID, warehouseID, 8))
	requireStatus(t, resp, http.StatusOK)
	var got woLinesView
	resp.decode(t, &got)
	if got.WONumber != wo.WONumber || got.QuantityPlanned != 8 {
		t.Errorf("wo_number %q -> %q, qty=%.2f", wo.WONumber, got.WONumber, got.QuantityPlanned)
	}
	if len(got.Lines) != 1 || got.Lines[0].QuantityRequired != 16 {
		t.Errorf("lines = %+v, want 1 baris 16 (2 x 8)", got.Lines)
	}

	var again woLinesView
	getJSON(t, srv.URL+"/work-orders/"+wo.ID).decode(t, &again)
	if len(again.Lines) != 1 {
		t.Errorf("GET setelah update: %d baris, want 1 (baris lama tidak boleh menumpuk)", len(again.Lines))
	}
}

func TestUpdateWorkOrder_SwitchingBOMReplacesComponents(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	bomA := mustSeedBOM(t, srv, companyID)
	bomB := mustSeedBOM(t, srv, companyID)
	warehouseID := uuid.NewString()
	wo := mustCreateWorkOrder(t, srv.URL, companyID, bomA.ID, warehouseID, 3)

	resp := putJSON(t, srv.URL+"/work-orders/"+wo.ID, woPayload(bomB.ID, warehouseID, 3))
	requireStatus(t, resp, http.StatusOK)
	var got woLinesView
	resp.decode(t, &got)
	if len(got.Lines) != 1 || got.Lines[0].ComponentProductID != bomB.ComponentProductID {
		t.Errorf("komponen = %+v, want komponen BOM B %s", got.Lines, bomB.ComponentProductID)
	}
}

func TestUpdateWorkOrder_FormulaStillRequiresWholeBatches(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	f := mustSeedFormulaBOM(t, srv, companyID, 1000, 60, 40)
	warehouseID := uuid.NewString()
	wo := mustCreateWorkOrder(t, srv.URL, companyID, f.ID, warehouseID, 2000)

	requireStatus(t, putJSON(t, srv.URL+"/work-orders/"+wo.ID, woPayload(f.ID, warehouseID, 1500)), http.StatusBadRequest)

	var after woLinesView
	getJSON(t, srv.URL+"/work-orders/"+wo.ID).decode(t, &after)
	if after.QuantityPlanned != 2000 {
		t.Errorf("qty berubah walau ditolak: %.2f", after.QuantityPlanned)
	}

	resp := putJSON(t, srv.URL+"/work-orders/"+wo.ID, woPayload(f.ID, warehouseID, 3000))
	requireStatus(t, resp, http.StatusOK)
	var ok woLinesView
	resp.decode(t, &ok)
	if len(ok.Lines) != 2 || ok.Lines[0].QuantityRequired != 1800 || ok.Lines[1].QuantityRequired != 1200 {
		t.Errorf("lines = %+v, want 1800 / 1200 (60%% / 40%% dari 3 batch x 1000)", ok.Lines)
	}
}

func TestUpdateWorkOrder_RejectedOnceStarted(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	bom := mustSeedBOM(t, srv, companyID)
	warehouseID := uuid.NewString()
	wo := mustCreateWorkOrder(t, srv.URL, companyID, bom.ID, warehouseID, 5)
	mustStartWorkOrder(t, srv.URL, wo.ID)

	requireStatus(t, putJSON(t, srv.URL+"/work-orders/"+wo.ID, woPayload(bom.ID, warehouseID, 9)), http.StatusConflict)

	var after woLinesView
	getJSON(t, srv.URL+"/work-orders/"+wo.ID).decode(t, &after)
	if after.QuantityPlanned != 5 {
		t.Errorf("qty berubah walau ditolak: %.2f", after.QuantityPlanned)
	}
}

func TestUpdateWorkOrder_RejectsBOMFromAnotherCompany(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	bom := mustSeedBOM(t, srv, companyID)
	foreign := mustSeedBOM(t, srv, newCompanyID(t))
	warehouseID := uuid.NewString()
	wo := mustCreateWorkOrder(t, srv.URL, companyID, bom.ID, warehouseID, 5)

	requireStatus(t, putJSON(t, srv.URL+"/work-orders/"+wo.ID, woPayload(foreign.ID, warehouseID, 5)), http.StatusConflict)

	var after woLinesView
	getJSON(t, srv.URL+"/work-orders/"+wo.ID).decode(t, &after)
	if len(after.Lines) != 1 || after.Lines[0].ComponentProductID != bom.ComponentProductID {
		t.Errorf("komponen berubah walau ditolak: %+v", after.Lines)
	}
}

func TestUpdateWorkOrder_Validation(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	bom := mustSeedBOM(t, srv, companyID)
	warehouseID := uuid.NewString()
	wo := mustCreateWorkOrder(t, srv.URL, companyID, bom.ID, warehouseID, 5)

	cases := map[string]map[string]any{
		"tanpa bom":       {"warehouse_id": warehouseID, "quantity_planned": 5, "planned_start_date": today()},
		"tanpa gudang":    {"bom_id": bom.ID, "quantity_planned": 5, "planned_start_date": today()},
		"qty nol":         {"bom_id": bom.ID, "warehouse_id": warehouseID, "quantity_planned": 0, "planned_start_date": today()},
		"tanggal salah":   {"bom_id": bom.ID, "warehouse_id": warehouseID, "quantity_planned": 5, "planned_start_date": "01-07-2026"},
		"tanggal selesai": {"bom_id": bom.ID, "warehouse_id": warehouseID, "quantity_planned": 5, "planned_start_date": today(), "planned_end_date": "x"},
	}
	for name, p := range cases {
		t.Run(name, func(t *testing.T) {
			requireStatus(t, putJSON(t, srv.URL+"/work-orders/"+wo.ID, p), http.StatusBadRequest)
		})
	}
	t.Run("BOM tidak ada", func(t *testing.T) {
		requireStatus(t, putJSON(t, srv.URL+"/work-orders/"+wo.ID, woPayload(uuid.NewString(), warehouseID, 5)), http.StatusNotFound)
	})
}
