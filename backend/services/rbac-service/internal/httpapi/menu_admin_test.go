package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func mustInsertModule(t *testing.T) string {
	t.Helper()
	code := "test_" + uuid.NewString()[:8]
	var id string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO modules (code, name, sort_order) VALUES ($1, $2, 9000) RETURNING id`, code, "Modul "+code).Scan(&id); err != nil {
		t.Fatalf("insert module test: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM modules WHERE id = $1`, id)
	})
	return id
}

func TestUpdateMenu_ChangesOnlyDisplayFields(t *testing.T) {
	srv := newServer(t)
	moduleID := moduleIDByCode(t, "hr")
	id := mustInsertMenu(t, moduleID, nil, true)

	resp := putJSON(t, srv.URL+"/menus/"+id, map[string]any{
		"name": "  Nama Baru  ", "icon": "bi-cart3", "sort_order": 42, "is_active": true,
	})
	requireStatus(t, resp, http.StatusOK)
	var got menuFixture
	resp.decode(t, &got)
	if got.Name != "Nama Baru" || got.Icon != "bi-cart3" || got.SortOrder != 42 || !got.IsActive {
		t.Errorf("menu = %+v, want nama dipangkas, ikon bi-cart3, urutan 42, aktif", got)
	}
	// Kunci izin dan rute tidak ikut berubah.
	if !strings.HasPrefix(got.Code, "test_") || !strings.HasPrefix(got.Path, "/test/") || got.ModuleID != moduleID {
		t.Errorf("code/path/module berubah: %+v", got)
	}
}

func TestUpdateMenu_EmptyIconClearsIt(t *testing.T) {
	srv := newServer(t)
	id := mustInsertMenu(t, moduleIDByCode(t, "hr"), nil, true)
	requireStatus(t, putJSON(t, srv.URL+"/menus/"+id, map[string]any{"name": "X", "icon": "", "sort_order": 1, "is_active": true}), http.StatusOK)

	var icon *string
	if err := pool.QueryRow(context.Background(), `SELECT icon FROM menus WHERE id = $1`, id).Scan(&icon); err != nil {
		t.Fatal(err)
	}
	if icon != nil {
		t.Errorf("icon = %q, want NULL", *icon)
	}
}

func TestUpdateMenu_Validation(t *testing.T) {
	srv := newServer(t)
	id := mustInsertMenu(t, moduleIDByCode(t, "hr"), nil, true)
	ok := map[string]any{"name": "Menu", "icon": "bi-cart3", "sort_order": 1, "is_active": true}
	with := func(k string, v any) map[string]any {
		m := map[string]any{}
		for kk, vv := range ok {
			m[kk] = vv
		}
		m[k] = v
		return m
	}
	cases := map[string]map[string]any{
		"nama kosong":           with("name", "   "),
		"nama terlalu panjang":  with("name", strings.Repeat("a", 256)),
		"ikon bukan bootstrap":  with("icon", "fa-home"),
		"ikon mengandung spasi": with("icon", "bi-cart 3"),
		"ikon berisi markup":    with("icon", "bi-x\"><script>"),
		"urutan negatif":        with("sort_order", -1),
		"urutan terlalu besar":  with("sort_order", 100001),
	}
	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			requireStatus(t, putJSON(t, srv.URL+"/menus/"+id, payload), http.StatusBadRequest)
		})
	}
	t.Run("payload bukan JSON", func(t *testing.T) {
		requireStatus(t, putRawJSON(t, srv.URL+"/menus/"+id, "bukan json"), http.StatusBadRequest)
	})
	t.Run("id bukan UUID", func(t *testing.T) {
		requireStatus(t, putJSON(t, srv.URL+"/menus/tidak-valid", ok), http.StatusNotFound)
	})
	t.Run("menu tidak ada", func(t *testing.T) {
		requireStatus(t, putJSON(t, srv.URL+"/menus/"+uuid.NewString(), ok), http.StatusNotFound)
	})
}

func TestUpdateMenu_AdminMenusCannotBeDeactivated(t *testing.T) {
	srv := newServer(t)
	for _, code := range []string{"audit_log", "menu_management", "role_management"} {
		id := menuIDByCode(t, "core", code)
		resp := putJSON(t, srv.URL+"/menus/"+id, map[string]any{"name": "X", "icon": "bi-x", "sort_order": 1, "is_active": false})
		requireStatus(t, resp, http.StatusConflict)

		var active bool
		var name string
		if err := pool.QueryRow(context.Background(), `SELECT is_active, name FROM menus WHERE id = $1`, id).Scan(&active, &name); err != nil {
			t.Fatal(err)
		}
		if !active || name == "X" {
			t.Errorf("%s berubah walau ditolak: aktif=%v nama=%q", code, active, name)
		}
	}
}

func TestUpdateMenu_DeactivatedMenuLeavesDefaultListButCanBeReactivated(t *testing.T) {
	srv := newServer(t)
	id := mustInsertMenu(t, moduleIDByCode(t, "hr"), nil, true)

	inList := func(url string) bool {
		var menus []menuFixture
		resp := getJSON(t, url)
		requireStatus(t, resp, http.StatusOK)
		resp.decode(t, &menus)
		for _, m := range menus {
			if m.ID == id {
				return true
			}
		}
		return false
	}
	if !inList(srv.URL + "/menus") {
		t.Fatal("menu aktif harus ada di daftar")
	}

	requireStatus(t, putJSON(t, srv.URL+"/menus/"+id, map[string]any{"name": "Mati", "icon": "bi-x", "sort_order": 1, "is_active": false}), http.StatusOK)

	if inList(srv.URL + "/menus") {
		t.Error("menu nonaktif tidak boleh ada di daftar bawaan (dipakai matriks izin)")
	}
	if !inList(srv.URL + "/menus?include_inactive=true") {
		t.Error("menu nonaktif harus tetap ditemukan lewat include_inactive=true supaya bisa diaktifkan lagi")
	}

	requireStatus(t, putJSON(t, srv.URL+"/menus/"+id, map[string]any{"name": "Hidup", "icon": "bi-x", "sort_order": 1, "is_active": true}), http.StatusOK)
	if !inList(srv.URL + "/menus") {
		t.Error("menu yang diaktifkan lagi harus kembali ke daftar")
	}
}

func TestUpdateModule_RenamesAndReorders(t *testing.T) {
	srv := newServer(t)
	id := mustInsertModule(t)

	resp := putJSON(t, srv.URL+"/modules/"+id, map[string]any{"name": " Modul Baru ", "sort_order": 7})
	requireStatus(t, resp, http.StatusOK)
	var got moduleFixture
	resp.decode(t, &got)
	if got.Name != "Modul Baru" || got.SortOrder != 7 || !strings.HasPrefix(got.Code, "test_") {
		t.Errorf("module = %+v, want nama dipangkas, urutan 7, code tetap", got)
	}
}

func TestUpdateModule_Validation(t *testing.T) {
	srv := newServer(t)
	id := mustInsertModule(t)
	cases := map[string]map[string]any{
		"nama kosong":          {"name": "", "sort_order": 1},
		"nama terlalu panjang": {"name": strings.Repeat("a", 256), "sort_order": 1},
		"urutan negatif":       {"name": "M", "sort_order": -5},
		"urutan terlalu besar": {"name": "M", "sort_order": 100001},
	}
	for name, p := range cases {
		t.Run(name, func(t *testing.T) {
			requireStatus(t, putJSON(t, srv.URL+"/modules/"+id, p), http.StatusBadRequest)
		})
	}
	requireStatus(t, putJSON(t, srv.URL+"/modules/"+uuid.NewString(), map[string]any{"name": "M", "sort_order": 1}), http.StatusNotFound)
	requireStatus(t, putJSON(t, srv.URL+"/modules/bukan-uuid", map[string]any{"name": "M", "sort_order": 1}), http.StatusNotFound)
}
