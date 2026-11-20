package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/FabianTrafada/web-hmdtif-be/internal/auth"
)

// Deps dibagikan ke semua paket endpoint. Jangan ditambah field baru
// tanpa memberi tahu pemilik modul lain.
type Deps struct {
	Pool    *pgxpool.Pool
	Storage ObjectStore // nil kalau object storage tidak dikonfigurasi
}

// NewAPI memasang huma di atas ServeMux standar. Swagger ada di /docs,
// spec OpenAPI ada di /openapi.json.
func NewAPI(mux *http.ServeMux, d *Deps) huma.API {
	cfg := huma.DefaultConfig("HMDTIF API", "1.0.0")
	cfg.Info.Description = "API website HMDTIF FILKOM UB"
	cfg.DocsRenderer = huma.DocsRendererSwaggerUI
	cfg.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"session": {Type: "apiKey", In: "cookie", Name: auth.CookieName},
	}

	api := humago.New(mux, cfg)

	// Middleware global: tempelkan user ke context kalau cookie-nya valid.
	// Endpoint publik tetap jalan walau tidak ada cookie.
	api.UseMiddleware(auth.AttachUser())
	// Simpan IP klien (tanpa port) untuk rate limit. Global supaya berlaku
	// untuk semua operasi, bukan hanya yang mendaftarkannya duluan.
	api.UseMiddleware(withClientIP)
	return api
}
