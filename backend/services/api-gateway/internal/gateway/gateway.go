package gateway

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/enterprise-digital-platform/api-gateway/internal/authz"
	"github.com/enterprise-digital-platform/api-gateway/internal/config"
	"github.com/enterprise-digital-platform/api-gateway/internal/metrics"
)

// publicRoutes tidak memerlukan Authorization header (login & refresh token
// harus bisa dipanggil sebelum client punya access token).
var publicRoutes = map[string]bool{
	"POST /api/auth/login":   true,
	"POST /api/auth/refresh": true,
}

// requestIDHeader ties one request's log lines together across the gateway
// and whichever service it gets proxied to (see internal/requestid in every
// other service) -- generated here if the caller didn't already send one,
// then forwarded on the outbound proxied request and echoed back to the
// caller for their own correlation.
const requestIDHeader = "X-Request-Id"

type route struct {
	prefix string // mis. "/api/auth"
	proxy  *httputil.ReverseProxy
}

func New(cfg *config.Config) http.Handler {
	routes := []route{
		{prefix: "/api/auth", proxy: newProxy(cfg.AuthServiceURL, "/api/auth")},
		{prefix: "/api/company", proxy: newProxy(cfg.CompanyServiceURL, "/api/company")},
		{prefix: "/api/rbac", proxy: newProxy(cfg.RBACServiceURL, "/api/rbac")},
		{prefix: "/api/audit", proxy: newProxy(cfg.AuditServiceURL, "/api/audit")},
		{prefix: "/api/finance", proxy: newProxy(cfg.FinanceServiceURL, "/api/finance")},
		{prefix: "/api/hr", proxy: newProxy(cfg.HRServiceURL, "/api/hr")},
		{prefix: "/api/sales", proxy: newProxy(cfg.SalesServiceURL, "/api/sales")},
		{prefix: "/api/purchasing", proxy: newProxy(cfg.PurchasingServiceURL, "/api/purchasing")},
		{prefix: "/api/warehouse", proxy: newProxy(cfg.WarehouseServiceURL, "/api/warehouse")},
		{prefix: "/api/production", proxy: newProxy(cfg.ProductionServiceURL, "/api/production")},
		{prefix: "/api/qc", proxy: newProxy(cfg.QCServiceURL, "/api/qc")},
		{prefix: "/api/asset", proxy: newProxy(cfg.AssetServiceURL, "/api/asset")},
		{prefix: "/api/ai-bi", proxy: newProxy(cfg.AIBIServiceURL, "/api/ai-bi")},
		{prefix: "/api/iot", proxy: newProxy(cfg.IoTServiceURL, "/api/iot")},
		{prefix: "/api/dw", proxy: newProxy(cfg.DWServiceURL, "/api/dw")},
		{prefix: "/api/crm", proxy: newProxy(cfg.CRMServiceURL, "/api/crm")},
		{prefix: "/api/ticketing", proxy: newProxy(cfg.TicketingServiceURL, "/api/ticketing")},
		{prefix: "/api/ecommerce", proxy: newProxy(cfg.EcommerceServiceURL, "/api/ecommerce")},
		{prefix: "/api/fleet", proxy: newProxy(cfg.FleetServiceURL, "/api/fleet")},
		{prefix: "/api/project", proxy: newProxy(cfg.ProjectServiceURL, "/api/project")},
		{prefix: "/api/rag", proxy: newProxy(cfg.RAGServiceURL, "/api/rag")},
	}

	// Satu enforcer dipakai bersama seluruh route: cache hak akses di dalamnya
	// hanya berguna kalau semua request memakai instance yang sama.
	enforcer := authz.NewEnforcer(authz.NewClient(cfg.RBACServiceURL, cfg.AuthzCacheTTL, cfg.AuthzStaleGrace))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","service":"api-gateway"}`))
	})
	mux.Handle("GET /metrics", metrics.Handler())

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		for _, rt := range routes {
			if strings.HasPrefix(r.URL.Path, rt.prefix+"/") || r.URL.Path == rt.prefix {
				handleRoute(cfg, enforcer, rt, w, r)
				return
			}
		}
		http.NotFound(w, r)
	})

	return withCORS(cfg.CORSAllowedOrigin, cfg.AppEnv == "development", withRequestID(metrics.Middleware(mux)))
}

func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(requestIDHeader)
		if id == "" {
			id = uuid.NewString()
		}
		// Mutating r.Header here means handleRoute's later
		// rt.proxy.ServeHTTP(w, r) call forwards the same header downstream
		// automatically -- ReverseProxy clones r into the outbound request.
		r.Header.Set(requestIDHeader, id)
		w.Header().Set(requestIDHeader, id)
		log.Printf("request_id=%s method=%s path=%s", id, r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func newProxy(target, stripPrefix string) *httputil.ReverseProxy {
	targetURL, err := url.Parse(target)
	if err != nil {
		log.Fatalf("api-gateway: invalid target URL %q: %v", target, err)
	}
	proxy := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(targetURL)
			path := strings.TrimPrefix(pr.In.URL.Path, stripPrefix)
			if path == "" {
				path = "/"
			}
			pr.Out.URL.Path = path
		},
	}
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("api-gateway: proxy error for %s: %v", r.URL.Path, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"error":"Service tujuan tidak dapat dihubungi"}`))
	}
	return proxy
}

func handleRoute(cfg *config.Config, enforcer *authz.Enforcer, rt route, w http.ResponseWriter, r *http.Request) {
	if !publicRoutes[requestKey(r)] {
		claims, err := authenticate(cfg.JWTSecret, r)
		if err != nil {
			writeJSONError(w, http.StatusUnauthorized, "Token tidak valid atau kedaluwarsa")
			return
		}
		r.Header.Set("X-User-Id", claims.Subject)
		r.Header.Set("X-User-Email", claims.Email)
		if claims.IsSuperAdmin {
			r.Header.Set("X-Is-Super-Admin", "true")
		} else {
			r.Header.Set("X-Is-Super-Admin", "false")
		}

		// Penegakan hak akses menyusul autentikasi, bukan menggantikannya:
		// header identitas di atas sudah terpasang lebih dulu supaya service
		// tujuan tetap menerima identitas yang sama seperti sebelumnya, dan
		// supaya log penolakan di bawah menyebut user yang benar.
		if cfg.AuthzEnforce {
			id := authz.Identity{UserID: claims.Subject, IsSuperAdmin: claims.IsSuperAdmin}
			if result := enforcer.Authorize(r, id); !result.Allowed() {
				log.Printf("request_id=%s authz_denied user=%s method=%s path=%s status=%d",
					r.Header.Get(requestIDHeader), claims.Subject, r.Method, r.URL.Path, result.Status)
				writeJSONError(w, result.Status, result.Message)
				return
			}
		}
	}
	rt.proxy.ServeHTTP(w, r)
}

func requestKey(r *http.Request) string {
	return r.Method + " " + r.URL.Path
}

type claims struct {
	Email        string `json:"email"`
	IsSuperAdmin bool   `json:"is_super_admin"`
	jwt.RegisteredClaims
}

func authenticate(secret string, r *http.Request) (*claims, error) {
	header := r.Header.Get("Authorization")
	tokenString, ok := strings.CutPrefix(header, "Bearer ")
	if !ok || tokenString == "" {
		return nil, jwt.ErrTokenMalformed
	}

	c := &claims{}
	token, err := jwt.ParseWithClaims(tokenString, c, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return c, nil
}

func withCORS(allowedOrigin string, allowLocalhost bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Untuk dev lokal, Vite bisa naik di port berbeda (3000, 3001, 3002, ...)
		// kalau port default terpakai proses lain -- izinkan origin localhost apa
		// pun, TAPI hanya saat APP_ENV=development. Di staging/produksi hanya
		// CORS_ALLOWED_ORIGIN yang diizinkan: halaman apa pun di mesin pengguna
		// (localhost) tidak boleh ikut memanggil API.
		origin := r.Header.Get("Origin")
		if allowLocalhost && (strings.HasPrefix(origin, "http://localhost:") || strings.HasPrefix(origin, "http://127.0.0.1:")) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		} else {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		// X-Company-Id ikut diizinkan karena penegakan hak akses memakainya
		// untuk endpoint yang tidak menyebut company di query maupun body
		// (lihat authz.companyID); tanpa baris ini browser memblokir header
		// itu sebelum request sempat berangkat.
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Company-Id, X-Request-Id")
		w.Header().Set("Vary", "Origin")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(`{"error":"` + message + `"}`))
}
