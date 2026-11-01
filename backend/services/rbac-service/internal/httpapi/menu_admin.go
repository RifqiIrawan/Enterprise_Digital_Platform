package httpapi

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/enterprise-digital-platform/rbac-service/internal/model"
)

// Manajemen tampilan menu dan module. SENGAJA hanya mengubah kolom tampilan
// (nama, ikon, urutan, aktif): code dan path adalah kunci izin dan rute
// frontend, jadi tidak boleh diubah dari sini; menu baru tetap lewat migrasi
// karena menu tanpa halaman hanya mengarah ke placeholder.

var iconPattern = regexp.MustCompile(`^bi-[a-z0-9]+(-[a-z0-9]+)*$`)

const maxSortOrder = 100000

type updateModuleRequest struct {
	Name      string `json:"name"`
	SortOrder int    `json:"sort_order"`
}

func (h *Handler) updateModule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "Module tidak ditemukan")
		return
	}
	var req updateModuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Payload tidak valid")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(req.Name) > 255 {
		writeError(w, http.StatusBadRequest, "Nama wajib diisi (maksimal 255 karakter)")
		return
	}
	if req.SortOrder < 0 || req.SortOrder > maxSortOrder {
		writeError(w, http.StatusBadRequest, "sort_order harus 0..100000")
		return
	}

	var m model.Module
	err := h.pool.QueryRow(r.Context(),
		`UPDATE modules SET name = $1, sort_order = $2 WHERE id = $3 RETURNING id, code, name, sort_order`,
		req.Name, req.SortOrder, id,
	).Scan(&m.ID, &m.Code, &m.Name, &m.SortOrder)
	if err == pgx.ErrNoRows {
		writeError(w, http.StatusNotFound, "Module tidak ditemukan")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal memperbarui module")
		return
	}

	h.events.Publish("rbac.module.updated", newAuditEvent("rbac.module.updated", nil, "update", "module", m.ID, m))
	writeJSON(w, http.StatusOK, m)
}

type updateMenuRequest struct {
	Name      string `json:"name"`
	Icon      string `json:"icon"`
	SortOrder int    `json:"sort_order"`
	IsActive  bool   `json:"is_active"`
}

// updateMenu mengubah tampilan satu menu. is_active=false bukan sekadar
// menyembunyikan dari sidebar: peta izin yang dipakai gateway hanya memuat
// menu aktif, jadi fitur di balik menu itu ditolak untuk SEMUA pengguna
// (Super Admin tetap lolos). Karena itu menu administrasi (/admin/...) tidak
// boleh dinonaktifkan dari sini -- kalau salah klik, justru halaman untuk
// memperbaikinya yang ikut hilang bagi admin non-super.
func (h *Handler) updateMenu(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "Menu tidak ditemukan")
		return
	}
	var req updateMenuRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Payload tidak valid")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Icon = strings.TrimSpace(req.Icon)
	if req.Name == "" || len(req.Name) > 255 {
		writeError(w, http.StatusBadRequest, "Nama wajib diisi (maksimal 255 karakter)")
		return
	}
	if req.Icon != "" && (len(req.Icon) > 100 || !iconPattern.MatchString(req.Icon)) {
		writeError(w, http.StatusBadRequest, "icon harus berupa nama Bootstrap Icons, mis. bi-cart3")
		return
	}
	if req.SortOrder < 0 || req.SortOrder > maxSortOrder {
		writeError(w, http.StatusBadRequest, "sort_order harus 0..100000")
		return
	}

	ctx := r.Context()
	var path string
	err := h.pool.QueryRow(ctx, `SELECT COALESCE(path, '') FROM menus WHERE id = $1`, id).Scan(&path)
	if err == pgx.ErrNoRows {
		writeError(w, http.StatusNotFound, "Menu tidak ditemukan")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal memuat menu")
		return
	}
	if !req.IsActive && strings.HasPrefix(path, "/admin/") {
		writeError(w, http.StatusConflict, "Menu administrasi tidak boleh dinonaktifkan")
		return
	}

	var m model.Menu
	err = h.pool.QueryRow(ctx, `
		UPDATE menus SET name = $1, icon = NULLIF($2, ''), sort_order = $3, is_active = $4
		WHERE id = $5
		RETURNING id, module_id, parent_id, code, name, COALESCE(path, ''), COALESCE(icon, ''), sort_order, is_active`,
		req.Name, req.Icon, req.SortOrder, req.IsActive, id,
	).Scan(&m.ID, &m.ModuleID, &m.ParentID, &m.Code, &m.Name, &m.Path, &m.Icon, &m.SortOrder, &m.IsActive)
	if err == pgx.ErrNoRows {
		writeError(w, http.StatusNotFound, "Menu tidak ditemukan")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal memperbarui menu")
		return
	}

	h.events.Publish("rbac.menu.updated", newAuditEvent("rbac.menu.updated", nil, "update", "menu", m.ID, m))
	writeJSON(w, http.StatusOK, m)
}
