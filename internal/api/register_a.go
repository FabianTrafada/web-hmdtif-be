package api

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/FabianTrafada/web-hmdtif-be/internal/config"
)

// RegisterA mendaftarkan auth + news + aspirasi.
// File ini milik pemilik jobdesk A. Ganti isinya, jangan ubah signature.
func RegisterA(api huma.API, d *Deps) {
	// Deps tidak membawa config, jadi dibaca di sini sekali saat startup.
	cfg := config.Load()

	registerAuth(api, d, cfg.SecureCookie)
	registerNews(api, d)
	registerAspirasi(api, d)
}
