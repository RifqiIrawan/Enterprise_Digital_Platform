package httpapi_test

import (
	"bytes"
	"io"
	"net/http"
	"testing"
)

func putRaw(t *testing.T, url string, body []byte) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPut, url, bytes.NewReader(body))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func TestCalibrationCertificate_UploadDownload(t *testing.T) {
	srv := newServer(t)
	companyID := newCompanyID(t)
	asset := mustSeedAsset(t, srv, companyID)
	c := mustCreateCalibration(t, srv, companyID, asset.ID, "2026-08-01", nil)
	url := srv.URL + "/calibrations/" + c.ID + "/certificate"
	pdf := []byte("%PDF-1.4\n%isi sertifikat\n")

	// Belum selesai -> ditolak.
	if got := putRaw(t, url+"?filename=a.pdf", pdf).StatusCode; got != http.StatusConflict {
		t.Fatalf("upload sebelum selesai = %d, want 409", got)
	}
	requireStatus(t, postJSON(t, srv.URL+"/calibrations/"+c.ID+"/complete", map[string]any{"performed_date": "2026-08-05", "result": "PASS"}), http.StatusOK)

	// Belum ada lampiran -> 404.
	if r, _ := http.Get(url); r.StatusCode != http.StatusNotFound {
		t.Fatalf("download tanpa lampiran = %d, want 404", r.StatusCode)
	}
	if got := putRaw(t, url, pdf).StatusCode; got != http.StatusBadRequest {
		t.Errorf("tanpa filename = %d, want 400", got)
	}
	// Tipe dinilai dari isi, bukan dari nama.
	if got := putRaw(t, url+"?filename=a.pdf", []byte("<html>bukan pdf</html>")).StatusCode; got != http.StatusUnsupportedMediaType {
		t.Errorf("isi bukan PDF/gambar = %d, want 415", got)
	}
	if got := putRaw(t, url+"?filename=a.pdf", make([]byte, 5<<20+1)).StatusCode; got != http.StatusRequestEntityTooLarge {
		t.Errorf("terlalu besar = %d, want 413", got)
	}

	if got := putRaw(t, url+"?filename=sertifikat.pdf", pdf).StatusCode; got != http.StatusOK {
		t.Fatalf("upload = %d, want 200", got)
	}
	r, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	body, _ := io.ReadAll(r.Body)
	if r.StatusCode != 200 || !bytes.Equal(body, pdf) || r.Header.Get("Content-Type") != "application/pdf" {
		t.Errorf("download: status=%d type=%q body=%q", r.StatusCode, r.Header.Get("Content-Type"), body)
	}

	// Daftar kalibrasi membawa nama berkas, bukan isinya.
	resp := doRequest(t, http.MethodGet, srv.URL+"/calibrations?company_id="+companyID, nil, "")
	var list []struct {
		ID   string  `json:"id"`
		Name *string `json:"certificate_file_name"`
	}
	resp.decode(t, &list)
	if len(list) == 0 || list[0].Name == nil || *list[0].Name != "sertifikat.pdf" {
		t.Errorf("daftar = %+v", list)
	}
}
