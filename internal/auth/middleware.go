package auth

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

// AttachUser membaca cookie session kalau ada. Cookie tidak valid diabaikan:
// endpoint publik tetap jalan, endpoint terlindungi menolak sendiri lewat
// MustUser.
func AttachUser() func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		req, _ := humago.Unwrap(ctx)
		if c, err := req.Cookie(CookieName); err == nil {
			if u, err := Parse(c.Value); err == nil {
				ctx = huma.WithValue(ctx, ctxKey{}, u)
			}
		}
		next(ctx)
	}
}

// NewCookie membentuk cookie sesi untuk response.
func NewCookie(token string, secure bool) *http.Cookie {
	return &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     CookiePath,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
		MaxAge:   int(CookieTTL.Seconds()),
	}
}

// ClearCookie dipakai endpoint logout.
func ClearCookie(secure bool) *http.Cookie {
	c := NewCookie("", secure)
	c.MaxAge = -1
	return c
}

// SetCookieHeader membentuk nilai header Set-Cookie dari cookie.
func SetCookieHeader(c *http.Cookie) string {
	return c.String()
}
