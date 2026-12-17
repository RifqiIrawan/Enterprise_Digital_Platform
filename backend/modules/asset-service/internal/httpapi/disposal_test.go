package httpapi_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

type disposalLine struct {
	AccountID    string  `json:"account_id"`
	DebitAmount  float64 `json:"debit_amount"`
	CreditAmount float64 `json:"credit_amount"`
}

func disposalBody(t *testing.T, raw []byte) (refType string, date string, lines []disposalLine) {
	t.Helper()
	var sent struct {
		EntryDate     string         `json:"entry_date"`
		ReferenceType string         `json:"reference_type"`
		Lines         []disposalLine `json:"lines"`
	}
	if err := json.Unmarshal(raw, &sent); err != nil {
		t.Fatalf("decode journal body: %v", err)
	}
	return sent.ReferenceType, sent.EntryDate, sent.Lines
}

// Aset 12jt disusutkan 1 bulan (akumulasi 1jt, nilai buku 11jt), dijual 12jt:
// laba 1jt. Jurnal harus seimbang dan aset berubah DISPOSED.
func TestDisposeAsset_GainJournal(t *testing.T) {
	srv, calls := newServerWithFinanceStub(t, false)
	companyID := newCompanyID(t)
	asset := mustSeedDepreciableAsset(t, srv, companyID, 12000000, 0, 12, "STRAIGHT_LINE", "2026-01-01")
	mustPostRun(t, srv, mustCreateRun(t, srv, companyID, "2026-01").ID)
	*calls = (*calls)[:0]

	accDep, cash, gain, assetAcc := uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString()
	resp := postJSON(t, srv.URL+"/assets/"+asset.ID+"/dispose", map[string]any{
		"disposal_date": "2026-03-15", "proceeds": 12000000, "asset_account_id": assetAcc,
		"accumulated_depreciation_account_id": accDep, "proceeds_account_id": cash, "gain_loss_account_id": gain,
	})
	requireStatus(t, resp, http.StatusOK)
	var got assetView
	resp.decode(t, &got)
	if got.Status != "DISPOSED" {
		t.Fatalf("status = %q", got.Status)
	}
	if len(*calls) != 2 {
		t.Fatalf("panggilan finance = %d, want 2", len(*calls))
	}
	ref, date, lines := disposalBody(t, (*calls)[0].body)
	if ref != "ASSET_DISPOSAL" || date != "2026-03-15" {
		t.Errorf("ref=%q date=%q", ref, date)
	}
	var debit, credit float64
	byAcc := map[string]disposalLine{}
	for _, l := range lines {
		debit += l.DebitAmount
		credit += l.CreditAmount
		byAcc[l.AccountID] = l
	}
	requireMoney(t, "total debit = total kredit", debit, credit)
	requireMoney(t, "akumulasi (debit)", byAcc[accDep].DebitAmount, 1000000)
	requireMoney(t, "kas (debit)", byAcc[cash].DebitAmount, 12000000)
	requireMoney(t, "aset (kredit)", byAcc[assetAcc].CreditAmount, 12000000)
	requireMoney(t, "laba (kredit)", byAcc[gain].CreditAmount, 1000000)

	// Dua kali dilepas ditolak tanpa jurnal baru.
	requireStatus(t, postJSON(t, srv.URL+"/assets/"+asset.ID+"/dispose", map[string]any{
		"disposal_date": "2026-03-16", "asset_account_id": assetAcc,
	}), http.StatusConflict)
	if len(*calls) != 2 {
		t.Errorf("finance dipanggil lagi: %d", len(*calls))
	}
}

// Dibuang tanpa hasil: seluruh nilai buku menjadi rugi (debit).
func TestDisposeAsset_LossWithoutProceeds(t *testing.T) {
	srv, calls := newServerWithFinanceStub(t, false)
	companyID := newCompanyID(t)
	asset := mustSeedDepreciableAsset(t, srv, companyID, 12000000, 0, 12, "STRAIGHT_LINE", "2026-01-01")
	mustPostRun(t, srv, mustCreateRun(t, srv, companyID, "2026-01").ID)
	*calls = (*calls)[:0]

	loss := uuid.NewString()
	requireStatus(t, postJSON(t, srv.URL+"/assets/"+asset.ID+"/dispose", map[string]any{
		"disposal_date": "2026-03-15", "asset_account_id": uuid.NewString(),
		"accumulated_depreciation_account_id": uuid.NewString(), "gain_loss_account_id": loss,
	}), http.StatusOK)
	_, _, lines := disposalBody(t, (*calls)[0].body)
	for _, l := range lines {
		if l.AccountID == loss {
			requireMoney(t, "rugi (debit)", l.DebitAmount, 11000000)
			return
		}
	}
	t.Fatal("baris rugi tidak ada")
}

func TestDisposeAsset_Validation(t *testing.T) {
	srv, calls := newServerWithFinanceStub(t, false)
	companyID := newCompanyID(t)
	asset := mustSeedDepreciableAsset(t, srv, companyID, 12000000, 0, 12, "STRAIGHT_LINE", "2026-01-01")
	url := srv.URL + "/assets/" + asset.ID + "/dispose"

	requireStatus(t, postJSON(t, url, map[string]any{"asset_account_id": uuid.NewString()}), http.StatusBadRequest)
	requireStatus(t, postJSON(t, url, map[string]any{"disposal_date": "2026-03-15"}), http.StatusBadRequest)
	// Hasil != nilai buku tanpa akun untung/rugi.
	requireStatus(t, postJSON(t, url, map[string]any{
		"disposal_date": "2026-03-15", "asset_account_id": uuid.NewString(), "proceeds": 5,
		"proceeds_account_id": uuid.NewString(),
	}), http.StatusBadRequest)
	requireStatus(t, postJSON(t, srv.URL+"/assets/"+uuid.NewString()+"/dispose", map[string]any{
		"disposal_date": "2026-03-15", "asset_account_id": uuid.NewString(),
	}), http.StatusNotFound)

	// Masuk run DRAFT -> ditolak.
	mustCreateRun(t, srv, companyID, "2026-01")
	requireStatus(t, postJSON(t, url, map[string]any{
		"disposal_date": "2026-03-15", "asset_account_id": uuid.NewString(),
		"accumulated_depreciation_account_id": uuid.NewString(), "gain_loss_account_id": uuid.NewString(),
	}), http.StatusConflict)
	if len(*calls) != 0 {
		t.Errorf("finance tidak boleh dipanggil: %d", len(*calls))
	}
}

func TestDisposeAsset_FinanceFailureLeavesActive(t *testing.T) {
	srv, _ := newServerWithFinanceStub(t, true)
	companyID := newCompanyID(t)
	asset := mustSeedDepreciableAsset(t, srv, companyID, 12000000, 0, 12, "STRAIGHT_LINE", "2026-01-01")
	requireStatus(t, postJSON(t, srv.URL+"/assets/"+asset.ID+"/dispose", map[string]any{
		"disposal_date": "2026-03-15", "asset_account_id": uuid.NewString(),
		"gain_loss_account_id": uuid.NewString(),
	}), http.StatusBadGateway)
	if got := fetchAsset(t, srv, companyID, asset.ID); got.Status != "ACTIVE" {
		t.Errorf("status = %q, want ACTIVE", got.Status)
	}
}
