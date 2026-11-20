package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/FabianTrafada/web-hmdtif-be/internal/auth"
	"github.com/FabianTrafada/web-hmdtif-be/internal/store"
)

type newsListInput struct {
	Category string `query:"category" enum:"PROKER,INFO,PRESTASI"`
	Q        string `query:"q" maxLength:"100"`
	PageInput
}

type newsListOutput struct {
	Body Envelope[[]store.News]
}

type newsGetInput struct {
	Slug string `path:"slug"`
}

type newsGetOutput struct {
	Body Envelope[store.News]
}

type newsCreateBody struct {
	Title       string     `json:"title" minLength:"1" maxLength:"200"`
	Excerpt     string     `json:"excerpt,omitempty" maxLength:"1000"`
	Body        string     `json:"body,omitempty"`
	ImageURL    string     `json:"image_url,omitempty" maxLength:"500"`
	Category    string     `json:"category" enum:"PROKER,INFO,PRESTASI"`
	IsFeatured  bool       `json:"is_featured,omitempty"`
	Status      string     `json:"status,omitempty" default:"draft" enum:"draft,published"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
}

type newsCreateInput struct {
	Body newsCreateBody
}

type newsCreateOutput struct {
	Body Envelope[store.News]
}

type newsUpdateBody struct {
	Title       *string    `json:"title,omitempty" maxLength:"200"`
	Excerpt     *string    `json:"excerpt,omitempty" maxLength:"1000"`
	Body        *string    `json:"body,omitempty"`
	ImageURL    *string    `json:"image_url,omitempty" maxLength:"500"`
	Category    *string    `json:"category,omitempty" enum:"PROKER,INFO,PRESTASI"`
	IsFeatured  *bool      `json:"is_featured,omitempty"`
	Status      *string    `json:"status,omitempty" enum:"draft,published"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
}

type newsUpdateInput struct {
	ID   string `path:"id" format:"uuid"`
	Body newsUpdateBody
}

type newsUpdateOutput struct {
	Body Envelope[store.News]
}

type newsDeleteInput struct {
	ID string `path:"id" format:"uuid"`
}

type newsDeleteOutput struct{}

func registerNews(api huma.API, d *Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "list-news",
		Method:      http.MethodGet,
		Path:        "/api/news",
		Tags:        []string{"news"},
		Summary:     "Daftar berita terbit",
	}, func(ctx context.Context, in *newsListInput) (*newsListOutput, error) {
		page := in.PageInput
		items, total, err := store.ListNews(ctx, d.Pool, store.NewsFilter{
			Category: in.Category,
			Q:        in.Q,
			Offset:   page.Offset(),
			Limit:    page.Limit,
		})
		if err != nil {
			return nil, err
		}

		out := &newsListOutput{}
		out.Body.Data = items
		out.Body.Meta = NewMeta(total, page.Page, page.Limit)
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-news",
		Method:      http.MethodGet,
		Path:        "/api/news/{slug}",
		Tags:        []string{"news"},
		Summary:     "Detail berita terbit",
	}, func(ctx context.Context, in *newsGetInput) (*newsGetOutput, error) {
		n, err := store.GetNewsBySlug(ctx, d.Pool, in.Slug)
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error404NotFound("berita tidak ditemukan")
		}
		if err != nil {
			return nil, err
		}

		out := &newsGetOutput{}
		out.Body.Data = *n
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "create-news",
		Method:        http.MethodPost,
		Path:          "/api/news",
		Tags:          []string{"news"},
		Summary:       "Buat berita",
		DefaultStatus: http.StatusCreated,
		Security:      []map[string][]string{{"session": {}}},
	}, func(ctx context.Context, in *newsCreateInput) (*newsCreateOutput, error) {
		u, err := requireNewsWriter(ctx)
		if err != nil {
			return nil, err
		}

		n := &store.News{
			Title:       in.Body.Title,
			Excerpt:     in.Body.Excerpt,
			Body:        in.Body.Body,
			ImageURL:    in.Body.ImageURL,
			Category:    in.Body.Category,
			IsFeatured:  in.Body.IsFeatured,
			Status:      in.Body.Status,
			PublishedAt: in.Body.PublishedAt,
			AuthorID:    &u.ID,
		}
		if err := store.CreateNews(ctx, d.Pool, n); err != nil {
			return nil, err
		}

		out := &newsCreateOutput{}
		out.Body.Data = *n
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "update-news",
		Method:      http.MethodPatch,
		Path:        "/api/news/{id}",
		Tags:        []string{"news"},
		Summary:     "Ubah berita",
		Security:    []map[string][]string{{"session": {}}},
	}, func(ctx context.Context, in *newsUpdateInput) (*newsUpdateOutput, error) {
		if _, err := requireNewsWriter(ctx); err != nil {
			return nil, err
		}

		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error400BadRequest("id tidak valid")
		}

		patch := store.NewsPatch{
			Title:       in.Body.Title,
			Excerpt:     in.Body.Excerpt,
			Body:        in.Body.Body,
			ImageURL:    in.Body.ImageURL,
			Category:    in.Body.Category,
			IsFeatured:  in.Body.IsFeatured,
			Status:      in.Body.Status,
			PublishedAt: in.Body.PublishedAt,
		}
		if patch == (store.NewsPatch{}) {
			return nil, huma.Error400BadRequest("tidak ada field yang diubah")
		}

		n, err := store.UpdateNews(ctx, d.Pool, id, patch)
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error404NotFound("berita tidak ditemukan")
		}
		if err != nil {
			return nil, err
		}

		out := &newsUpdateOutput{}
		out.Body.Data = *n
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "delete-news",
		Method:        http.MethodDelete,
		Path:          "/api/news/{id}",
		Tags:          []string{"news"},
		Summary:       "Hapus berita",
		DefaultStatus: http.StatusNoContent,
		Security:      []map[string][]string{{"session": {}}},
	}, func(ctx context.Context, in *newsDeleteInput) (*newsDeleteOutput, error) {
		if _, err := requireNewsWriter(ctx); err != nil {
			return nil, err
		}

		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error400BadRequest("id tidak valid")
		}

		if err := store.DeleteNews(ctx, d.Pool, id); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("berita tidak ditemukan")
			}
			return nil, err
		}
		return &newsDeleteOutput{}, nil
	})
}

func requireNewsWriter(ctx context.Context) (*auth.User, error) {
	u, err := auth.MustUser(ctx)
	if err != nil {
		return nil, huma.Error401Unauthorized("belum login")
	}
	if !auth.CanWrite(u, "news", nil) {
		return nil, huma.Error403Forbidden("tidak berhak menulis berita")
	}
	return u, nil
}
