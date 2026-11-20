package api

import "github.com/danielgtaylor/huma/v2"

// RegisterFiles mendaftarkan endpoint upload ke Neon Object Storage.
// Tidak melakukan apa-apa kalau Deps.Storage nil.
func RegisterFiles(api huma.API, d *Deps) {
	registerFiles(api, d)
}
