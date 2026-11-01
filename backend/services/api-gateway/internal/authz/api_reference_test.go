package authz

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// dokumentasi/17_API_Documentation.md memuat tabel referensi endpoint yang
// DIHASILKAN dari tabel kebijakan gateway (Rules). Tabel yang ditulis tangan
// ketinggalan: sebelum ini hanya ±97 dari 284 rule yang terdokumentasi. Tes ini
// menolak dokumen yang tidak sama dengan tabel kebijakan, sehingga endpoint
// baru tidak bisa ditambahkan tanpa muncul di dokumentasi.
//
// Perbarui dokumen dengan:
//
//	go test ./internal/authz -run TestAPIDocumentationMatchesGatewayPolicy -update-api-doc
var updateAPIDoc = flag.Bool("update-api-doc", false, "tulis ulang bagian referensi di 17_API_Documentation.md")

const (
	apiDocBegin = "<!-- BEGIN GENERATED: gateway policy (jangan edit tangan; lihat api_reference_test.go) -->"
	apiDocEnd   = "<!-- END GENERATED -->"
)

func describeRequirement(r Requirement) string {
	var out string
	switch r.kind {
	case kindAuthenticated:
		out = "Login saja"
	case kindInternal:
		out = "Internal (ditolak di gateway)"
	default:
		parts := make([]string, 0, len(r.needs))
		for _, n := range r.needs {
			a := string(n.Action)
			parts = append(parts, fmt.Sprintf("%s `%s`", strings.ToUpper(a[:1])+a[1:], n.Menu))
		}
		if len(parts) == 1 {
			out = parts[0]
		} else {
			out = "Salah satu: " + strings.Join(parts, ", ")
		}
	}
	if r.selfParam != "" {
		out += fmt.Sprintf(" (atau diri sendiri lewat `%s`)", r.selfParam)
	}
	return out
}

func renderAPIReference() string {
	byService := map[string][]Rule{}
	for _, rule := range Rules {
		segs := strings.Split(strings.TrimPrefix(rule.Pattern, "/api/"), "/")
		byService[segs[0]] = append(byService[segs[0]], rule)
	}
	services := make([]string, 0, len(byService))
	for s := range byService {
		services = append(services, s)
	}
	sort.Strings(services)

	var b strings.Builder
	b.WriteString(apiDocBegin + "\n\n")
	b.WriteString("## Referensi Lengkap Endpoint (dari kebijakan gateway)\n\n")
	b.WriteString("Setiap endpoint yang dilewatkan gateway beserta izin yang dituntutnya, dihasilkan dari tabel kebijakan `api-gateway/internal/authz/policy.go`. `*` adalah satu segmen path (biasanya id). \"Salah satu\" berarti hak pada salah satu menu itu sudah cukup. Endpoint di luar tabel ini ditolak (403), kecuali rute publik `POST /api/auth/login` dan `POST /api/auth/refresh` (ditangani sebelum tabel kebijakan).\n")
	for _, s := range services {
		rules := byService[s]
		sort.SliceStable(rules, func(i, j int) bool {
			if rules[i].Pattern != rules[j].Pattern {
				return rules[i].Pattern < rules[j].Pattern
			}
			return rules[i].Method < rules[j].Method
		})
		fmt.Fprintf(&b, "\n### %s\n\n| Method | Path | Izin |\n|--------|------|------|\n", s)
		for _, r := range rules {
			fmt.Fprintf(&b, "| %s | `%s` | %s |\n", r.Method, r.Pattern, describeRequirement(r.Req))
		}
	}
	b.WriteString("\n" + apiDocEnd)
	return b.String()
}

func findAPIDoc(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		candidate := filepath.Join(dir, "dokumentasi", "17_API_Documentation.md")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("tidak menemukan dokumentasi/17_API_Documentation.md dari working directory test")
		}
		dir = parent
	}
}

func TestAPIDocumentationMatchesGatewayPolicy(t *testing.T) {
	path := findAPIDoc(t)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	crlf := strings.Contains(string(raw), "\r\n")
	doc := strings.ReplaceAll(string(raw), "\r\n", "\n")
	want := renderAPIReference()

	start := strings.Index(doc, apiDocBegin)
	end := strings.Index(doc, apiDocEnd)
	hasBlock := start >= 0 && end > start

	if hasBlock && doc[start:end+len(apiDocEnd)] == want {
		return
	}
	if !*updateAPIDoc {
		if !hasBlock {
			t.Fatal("17_API_Documentation.md belum punya bagian referensi hasil generate; jalankan dengan -update-api-doc")
		}
		t.Fatal("17_API_Documentation.md tidak sama dengan tabel kebijakan gateway (ada endpoint yang ditambah/diubah/dihapus); jalankan dengan -update-api-doc lalu commit hasilnya")
	}

	var updated string
	if hasBlock {
		updated = doc[:start] + want + doc[end+len(apiDocEnd):]
	} else {
		updated = strings.TrimRight(doc, "\n") + "\n\n---\n\n" + want + "\n"
	}
	if crlf {
		updated = strings.ReplaceAll(updated, "\n", "\r\n")
	}
	if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("memperbarui %s", path)
}
