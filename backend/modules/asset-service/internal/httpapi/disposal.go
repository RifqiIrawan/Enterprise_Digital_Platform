package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/enterprise-digital-platform/asset-service/internal/model"

	"github.com/enterprise-digital-platform/asset-service/internal/financeclient"
)

type disposeAssetRequest struct {
	DisposalDate string  `json:"disposal_date"`
	Proceeds     float64 `json:"proceeds"`
	// Akun yang dipakai tergantung angkanya: akumulasi hanya bila aset sudah
	// disusutkan, kas/piutang hanya bila ada hasil penjualan, untung/rugi hanya
	// bila hasil != nilai buku.
	AssetAccountID                   string `json:"asset_account_id"`
	AccumulatedDepreciationAccountID string `json:"accumulated_depreciation_account_id"`
	ProceedsAccountID                string `json:"proceeds_account_id"`
	GainLossAccountID                string `json:"gain_loss_account_id"`
}

// disposeAsset melepas aset dan memposting jurnalnya:
//
//	Debit  Akumulasi Penyusutan   akumulasi
//	Debit  Kas/Piutang            hasil pelepasan (bila > 0)
//	Debit  Rugi Pelepasan         nilai buku - hasil (bila rugi)
//	Kredit Aset                   harga perolehan
//	Kredit Laba Pelepasan         hasil - nilai buku (bila laba)
//
// Urutan sama seperti posting penyusutan: finance-service dipanggil dulu, status
// DISPOSED baru ditulis setelah jurnalnya ada, sehingga kegagalan finance
// meninggalkan aset tetap aktif dan bisa diulang.
func (h *Handler) disposeAsset(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	actor := actorFromHeader(r)
	ctx := r.Context()

	var req disposeAssetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Payload tidak valid")
		return
	}
	date, err := time.Parse("2006-01-02", req.DisposalDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "disposal_date wajib diisi dengan format YYYY-MM-DD")
		return
	}
	if req.Proceeds < 0 || req.AssetAccountID == "" {
		writeError(w, http.StatusBadRequest, "asset_account_id wajib diisi dan proceeds tidak boleh negatif")
		return
	}

	var a model.Asset
	if err := scanAsset(h.pool.QueryRow(ctx, `SELECT `+assetColumns+` FROM assets WHERE id = $1`, id), &a); err == pgx.ErrNoRows {
		writeError(w, http.StatusNotFound, "Aset tidak ditemukan")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal memuat aset")
		return
	}
	if a.Status == "DISPOSED" {
		writeError(w, http.StatusConflict, "Aset ini sudah dilepas")
		return
	}

	// Run DRAFT yang memuat aset ini akan menaikkan akumulasinya setelah aset
	// dilepas dan jurnalnya sudah menutup akumulasi lama.
	var inDraft bool
	if err := h.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM depreciation_entries e JOIN depreciation_runs r ON r.id = e.run_id
		               WHERE e.asset_id = $1 AND r.status = 'DRAFT')`, id).Scan(&inDraft); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal memeriksa perhitungan penyusutan")
		return
	}
	if inDraft {
		writeError(w, http.StatusConflict, "Aset ini masih ada di perhitungan penyusutan berstatus DRAFT; posting atau hapus dulu")
		return
	}

	bookValue := round2(a.AcquisitionCost - a.AccumulatedDepreciation)
	diff := round2(req.Proceeds - bookValue) // > 0 laba, < 0 rugi
	if a.AccumulatedDepreciation > 0 && req.AccumulatedDepreciationAccountID == "" {
		writeError(w, http.StatusBadRequest, "accumulated_depreciation_account_id wajib diisi untuk aset yang sudah disusutkan")
		return
	}
	if req.Proceeds > 0 && req.ProceedsAccountID == "" {
		writeError(w, http.StatusBadRequest, "proceeds_account_id wajib diisi bila ada hasil pelepasan")
		return
	}
	if diff != 0 && req.GainLossAccountID == "" {
		writeError(w, http.StatusBadRequest, "gain_loss_account_id wajib diisi bila hasil pelepasan berbeda dari nilai buku")
		return
	}

	lines := []financeclient.JournalLineInput{}
	if a.AccumulatedDepreciation > 0 {
		lines = append(lines, financeclient.JournalLineInput{AccountID: req.AccumulatedDepreciationAccountID, DebitAmount: a.AccumulatedDepreciation, Description: "Penutupan akumulasi penyusutan " + a.AssetCode})
	}
	if req.Proceeds > 0 {
		lines = append(lines, financeclient.JournalLineInput{AccountID: req.ProceedsAccountID, DebitAmount: req.Proceeds, Description: "Hasil pelepasan " + a.AssetCode})
	}
	if diff < 0 {
		lines = append(lines, financeclient.JournalLineInput{AccountID: req.GainLossAccountID, DebitAmount: -diff, Description: "Rugi pelepasan " + a.AssetCode})
	}
	lines = append(lines, financeclient.JournalLineInput{AccountID: req.AssetAccountID, CreditAmount: a.AcquisitionCost, Description: "Pelepasan aset " + a.AssetCode})
	if diff > 0 {
		lines = append(lines, financeclient.JournalLineInput{AccountID: req.GainLossAccountID, CreditAmount: diff, Description: "Laba pelepasan " + a.AssetCode})
	}

	entry, err := h.finance.CreateAndPostJournalEntry(headerValue(actor), financeclient.CreateJournalEntryRequest{
		CompanyID:     a.CompanyID,
		EntryDate:     req.DisposalDate,
		Description:   "Pelepasan aset " + a.AssetCode + " - " + a.Name,
		ReferenceType: "ASSET_DISPOSAL",
		ReferenceID:   &a.ID,
		Lines:         lines,
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("Gagal memposting jurnal pelepasan ke finance-service: %v", err))
		return
	}

	err = scanAsset(h.pool.QueryRow(ctx, `
		UPDATE assets SET status = 'DISPOSED', disposal_date = $1, disposal_proceeds = $2, disposal_journal_entry_id = $3, updated_at = now()
		WHERE id = $4 AND status <> 'DISPOSED'
		RETURNING `+assetColumns, date, req.Proceeds, entry.ID, id), &a)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Jurnal sudah diposting di finance-service, tetapi gagal memperbarui status aset")
		return
	}

	h.events.Publish("asset.disposed", newAuditEvent("asset.disposed", actor, &a.CompanyID, "update", "asset", a.ID, a))
	writeJSON(w, http.StatusOK, a)
}
