package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func serveHeaders(t *testing.T, production bool, path string) http.Header {
	t.Helper()

	handler := SecurityHeaders(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
		production,
	)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec.Result().Header
}

// Header keamanan membungkus seluruh mux, termasuk 404 dan /docs.
func TestSecurityHeadersApplied(t *testing.T) {
	header := serveHeaders(t, false, "/api/news")

	want := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
		"Permissions-Policy":     "geolocation=(), camera=(), microphone=()",
	}

	for key, value := range want {
		if got := header.Get(key); got != value {
			t.Errorf("%s = %q, mau %q", key, got, value)
		}
	}
}

// Swagger UI memuat aset dari CDN, jadi CSP ketat tidak boleh dipasang di
// sana. Kalau salah, halaman /docs kosong.
func TestSecurityHeadersCSP(t *testing.T) {
	cases := []struct {
		path    string
		wantCSP bool
	}{
		{"/api/news", true},
		{"/api/login", true},
		{"/docs", false},
		{"/openapi.json", false},
		{"/schemas/ErrorModel.json", false},
	}

	for _, c := range cases {
		t.Run(c.path, func(t *testing.T) {
			header := serveHeaders(t, false, c.path)
			got := header.Get("Content-Security-Policy")

			if c.wantCSP && got == "" {
				t.Fatal("CSP hilang untuk response API")
			}
			if !c.wantCSP && got != "" {
				t.Fatalf("CSP tidak boleh dipasang di %s, dapat %q", c.path, got)
			}
		})
	}
}

// HSTS hanya masuk akal di belakang HTTPS; memasangnya di dev membuat
// browser menyimpan aturan untuk localhost.
func TestSecurityHeadersHSTSByEnvironment(t *testing.T) {
	if got := serveHeaders(t, false, "/api/news").Get("Strict-Transport-Security"); got != "" {
		t.Fatalf("HSTS di non-produksi = %q, mau kosong", got)
	}

	if got := serveHeaders(t, true, "/api/news").Get("Strict-Transport-Security"); got == "" {
		t.Fatal("HSTS hilang di produksi")
	}
}
