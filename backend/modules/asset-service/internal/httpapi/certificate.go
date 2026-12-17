package httpapi

import (
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5"
)

const maxCertificateBytes = 5 << 20 // 5 MB

// Tipe ditentukan dari ISI berkas (http.DetectContentType), bukan dari header
// klien: nama/Content-Type yang dikirim klien bisa berbohong.
var certificateTypes = map[string]bool{"application/pdf": true, "image/png": true, "image/jpeg": true}

// uploadCalibrationCertificate menyimpan lampiran (badan request mentah, nama
// berkas lewat ?filename=). Hanya kalibrasi COMPLETED: sertifikat adalah hasil
// kalibrasi, tidak ada gunanya sebelum dikerjakan. Mengunggah lagi menimpa.
func (h *Handler) uploadCalibrationCertificate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	name := strings.TrimSpace(r.URL.Query().Get("filename"))
	if name == "" || len(name) > 255 {
		writeError(w, http.StatusBadRequest, "filename wajib diisi (maks. 255 karakter)")
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxCertificateBytes))
	if err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, "Berkas terlalu besar (maks. 5 MB)")
		return
	}
	if len(data) == 0 {
		writeError(w, http.StatusBadRequest, "Berkas kosong")
		return
	}
	contentType := http.DetectContentType(data)
	if !certificateTypes[contentType] {
		writeError(w, http.StatusUnsupportedMediaType, "Berkas harus PDF, PNG, atau JPEG")
		return
	}

	var companyID string
	tag := h.pool.QueryRow(r.Context(), `
		UPDATE calibrations SET certificate_file_name = $1, certificate_content_type = $2, certificate_data = $3, updated_at = now()
		WHERE id = $4 AND status = 'COMPLETED'
		RETURNING company_id`, name, contentType, data, id)
	if err := tag.Scan(&companyID); err == pgx.ErrNoRows {
		// Dibedakan agar pesan tidak menyesatkan.
		var exists bool
		_ = h.pool.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM calibrations WHERE id = $1)`, id).Scan(&exists)
		if !exists {
			writeError(w, http.StatusNotFound, "Kalibrasi tidak ditemukan")
		} else {
			writeError(w, http.StatusConflict, "Lampiran hanya bisa ditambahkan ke kalibrasi yang sudah selesai")
		}
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal menyimpan lampiran")
		return
	}

	h.events.Publish("asset.calibration.certificate_uploaded", newAuditEvent("asset.calibration.certificate_uploaded", actorFromHeader(r), &companyID, "update", "calibration", id, map[string]any{"file_name": name, "size": len(data)}))
	writeJSON(w, http.StatusOK, map[string]any{"certificate_file_name": name, "size": len(data), "content_type": contentType})
}

func (h *Handler) downloadCalibrationCertificate(w http.ResponseWriter, r *http.Request) {
	var name, contentType *string
	var data []byte
	err := h.pool.QueryRow(r.Context(),
		`SELECT certificate_file_name, certificate_content_type, certificate_data FROM calibrations WHERE id = $1`,
		r.PathValue("id")).Scan(&name, &contentType, &data)
	if err == pgx.ErrNoRows || (err == nil && name == nil) {
		writeError(w, http.StatusNotFound, "Lampiran sertifikat tidak ditemukan")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal memuat lampiran")
		return
	}
	w.Header().Set("Content-Type", *contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(*name))
	_, _ = w.Write(data)
}
