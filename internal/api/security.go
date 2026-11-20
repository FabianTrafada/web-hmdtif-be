package api

import (
	"net/http"
	"strings"
)

// SecurityHeaders membungkus ServeMux supaya header keamanan ikut terkirim
// juga untuk 404 dan halaman /docs, bukan hanya operasi huma.
func SecurityHeaders(next http.Handler, production bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "geolocation=(), camera=(), microphone=()")

		// Swagger UI memuat script dan style dari CDN, jadi CSP ketat hanya
		// dipasang untuk response JSON API.
		if !isDocsPath(r.URL.Path) {
			h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; base-uri 'none'")
		}

		if production {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}

		next.ServeHTTP(w, r)
	})
}

func isDocsPath(p string) bool {
	for _, prefix := range []string{"/docs", "/openapi", "/schemas"} {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return false
}
