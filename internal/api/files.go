package api

import (
	"context"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/FabianTrafada/web-hmdtif-be/internal/auth"
)

// files menangani unggah gambar ke Neon Object Storage.
type files struct {
	store ObjectStore
}

// ObjectStore adalah bagian storage yang dipakai handler, supaya handler
// tidak bergantung pada SDK S3.
type ObjectStore interface {
	Bucket() string
	PublicURL(key string) string
	Put(ctx context.Context, key string, body []byte, contentType string) error
	Delete(ctx context.Context, key string) error
}

const maxUploadBytes = 5 << 20

// Hanya gambar raster. SVG sengaja tidak diizinkan: SVG bisa memuat script
// dan disajikan dari origin yang sama dengan file lain.
var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

type uploadInput struct {
	RawBody huma.MultipartFormFiles[struct {
		File huma.FormFile `form:"file" required:"true"`
	}]
}

type uploadOutput struct {
	Body Envelope[FileResponse]
}

type FileResponse struct {
	Key      string `json:"key"`
	URL      string `json:"url"`
	Size     int64  `json:"size"`
	MimeType string `json:"mime_type"`
	Bucket   string `json:"bucket"`
}

type fileKeyInput struct {
	Key string `path:"key" doc:"Nama objek di bucket"`
}

type fileOutput struct {
	Body Envelope[FileResponse]
}

type deleteFileOutput struct{}

func registerFiles(api huma.API, d *Deps) {
	if d.Storage == nil {
		return
	}
	f := &files{store: d.Storage}
	session := []map[string][]string{{"session": {}}}

	huma.Register(api, huma.Operation{
		OperationID:   "upload-file",
		Method:        http.MethodPost,
		Path:          "/api/files",
		Summary:       "Unggah gambar (jpeg, png, webp, gif)",
		Tags:          []string{"files"},
		Security:      session,
		DefaultStatus: http.StatusCreated,
	}, f.upload)

	huma.Register(api, huma.Operation{
		OperationID: "get-file-url",
		Method:      http.MethodGet,
		Path:        "/api/files/{key}",
		Summary:     "URL publik sebuah gambar",
		Tags:        []string{"files"},
	}, f.url)

	huma.Register(api, huma.Operation{
		OperationID: "delete-file",
		Method:      http.MethodDelete,
		Path:        "/api/files/{key}",
		Summary:     "Hapus gambar dari bucket",
		Tags:        []string{"files"},
		Security:    session,
	}, f.delete)
}

func (f *files) upload(ctx context.Context, in *uploadInput) (*uploadOutput, error) {
	u, err := auth.MustUser(ctx)
	if err != nil {
		return nil, huma.Error401Unauthorized("perlu login")
	}
	if !auth.CanWrite(u, "files", nil) {
		return nil, huma.Error403Forbidden("tidak boleh mengunggah file")
	}

	file := in.RawBody.Data().File
	if !file.IsSet {
		return nil, huma.Error400BadRequest("file wajib diisi")
	}
	if file.Size > maxUploadBytes {
		return nil, huma.Error400BadRequest("ukuran gambar maksimal 5 MiB")
	}

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, huma.Error400BadRequest("gagal membaca file")
	}

	// Tipe ditentukan dari isi file, bukan dari Content-Type kiriman klien:
	// klien bisa mengaku image/png sambil mengirim HTML.
	sniffed := http.DetectContentType(data)
	if i := strings.IndexByte(sniffed, ';'); i >= 0 {
		sniffed = strings.TrimSpace(sniffed[:i])
	}
	ext, ok := allowedImageTypes[sniffed]
	if !ok {
		return nil, huma.Error400BadRequest("hanya gambar jpeg, png, webp, atau gif")
	}

	key := uuid.NewString() + ext
	if err := f.store.Put(ctx, key, data, sniffed); err != nil {
		log.Printf("upload gagal (key=%s): %v", key, err)
		return nil, huma.Error500InternalServerError("gagal mengunggah gambar")
	}

	out := &uploadOutput{}
	out.Body.Data = FileResponse{
		Key:      key,
		URL:      f.store.PublicURL(key),
		Size:     int64(len(data)),
		MimeType: sniffed,
		Bucket:   f.store.Bucket(),
	}
	return out, nil
}

// url hanya membentuk URL dari key. Bucket public_read, jadi tidak ada
// rahasia yang bocor dan tidak perlu auth.
func (f *files) url(_ context.Context, in *fileKeyInput) (*fileOutput, error) {
	if _, ok := allowedImageTypes[mimeForExt(in.Key)]; !ok {
		return nil, huma.Error404NotFound("objek tidak ditemukan")
	}
	out := &fileOutput{}
	out.Body.Data = FileResponse{
		Key:    in.Key,
		URL:    f.store.PublicURL(in.Key),
		Bucket: f.store.Bucket(),
	}
	return out, nil
}

func (f *files) delete(ctx context.Context, in *fileKeyInput) (*deleteFileOutput, error) {
	u, err := auth.MustUser(ctx)
	if err != nil {
		return nil, huma.Error401Unauthorized("perlu login")
	}
	if !auth.CanWrite(u, "files", nil) {
		return nil, huma.Error403Forbidden("tidak boleh menghapus file")
	}
	if err := f.store.Delete(ctx, in.Key); err != nil {
		log.Printf("hapus objek gagal (key=%s): %v", in.Key, err)
		return nil, huma.Error500InternalServerError("gagal menghapus gambar")
	}
	return nil, nil
}

func mimeForExt(key string) string {
	for mime, ext := range allowedImageTypes {
		if strings.HasSuffix(strings.ToLower(key), ext) {
			return mime
		}
	}
	return ""
}
