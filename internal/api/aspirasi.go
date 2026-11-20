package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/FabianTrafada/web-hmdtif-be/internal/auth"
	"github.com/FabianTrafada/web-hmdtif-be/internal/store"
)

type aspirasiCreateBody struct {
	Body        string `json:"body" minLength:"1" maxLength:"2000"`
	IsAnonymous bool   `json:"is_anonymous,omitempty"`
	Category    string `json:"category,omitempty" default:"umum" maxLength:"50"`
}

type aspirasiCreateInput struct {
	Body aspirasiCreateBody
}

type aspirasiCreateOutput struct {
	Body Envelope[store.Aspirasi]
}

type aspirasiListInput struct {
	Status string `query:"status" enum:"baru,diproses,selesai,ditolak"`
	PageInput
}

type aspirasiListOutput struct {
	Body Envelope[[]store.Aspirasi]
}

type aspirasiUpdateBody struct {
	Status     *string `json:"status,omitempty" enum:"baru,diproses,selesai,ditolak"`
	Response   *string `json:"response,omitempty" maxLength:"2000"`
	AssignedTo *string `json:"assigned_to,omitempty" enum:"advokesma,senat"`
	SenatNote  *string `json:"senat_note,omitempty" maxLength:"2000"`
}

type aspirasiUpdateInput struct {
	ID   string `path:"id" format:"uuid"`
	Body aspirasiUpdateBody
}

type aspirasiUpdateOutput struct {
	Body Envelope[store.Aspirasi]
}

func registerAspirasi(api huma.API, d *Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "create-aspirasi",
		Method:        http.MethodPost,
		Path:          "/api/aspirasi",
		Tags:          []string{"aspirasi"},
		Summary:       "Kirim aspirasi",
		DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, in *aspirasiCreateInput) (*aspirasiCreateOutput, error) {
		if !aspirasiLimiter.Allow(clientIP(ctx)) {
			return nil, huma.Error429TooManyRequests("terlalu banyak kiriman, coba lagi nanti")
		}

		a := &store.Aspirasi{
			Body:        in.Body.Body,
			IsAnonymous: in.Body.IsAnonymous,
			Category:    in.Body.Category,
		}
		if err := store.CreateAspirasi(ctx, d.Pool, a); err != nil {
			return nil, err
		}

		out := &aspirasiCreateOutput{}
		out.Body.Data = *a
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "list-aspirasi",
		Method:      http.MethodGet,
		Path:        "/api/aspirasi",
		Tags:        []string{"aspirasi"},
		Summary:     "Daftar aspirasi (ADVOKESMA/Senat)",
		Security:    []map[string][]string{{"session": {}}},
	}, func(ctx context.Context, in *aspirasiListInput) (*aspirasiListOutput, error) {
		u, err := auth.MustUser(ctx)
		if err != nil {
			return nil, huma.Error401Unauthorized("belum login")
		}
		if !auth.IsMember(u, "advokesma", "senat") {
			return nil, huma.Error403Forbidden("tidak berhak melihat aspirasi")
		}

		page := in.PageInput
		items, total, err := store.ListAspirasi(ctx, d.Pool, in.Status, page.Offset(), page.Limit)
		if err != nil {
			return nil, err
		}

		out := &aspirasiListOutput{}
		out.Body.Data = items
		out.Body.Meta = NewMeta(total, page.Page, page.Limit)
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "update-aspirasi",
		Method:      http.MethodPatch,
		Path:        "/api/aspirasi/{id}",
		Tags:        []string{"aspirasi"},
		Summary:     "Tanggapi aspirasi (ADVOKESMA/Senat)",
		Security:    []map[string][]string{{"session": {}}},
	}, func(ctx context.Context, in *aspirasiUpdateInput) (*aspirasiUpdateOutput, error) {
		u, err := auth.MustUser(ctx)
		if err != nil {
			return nil, huma.Error401Unauthorized("belum login")
		}
		if !auth.IsMember(u, "advokesma", "senat") {
			return nil, huma.Error403Forbidden("tidak berhak menanggapi aspirasi")
		}

		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error400BadRequest("id tidak valid")
		}

		isAdvokesma := u.IsAdmin || u.DeptSlug == "advokesma"
		isSenat := u.IsAdmin || u.DeptSlug == "senat"

		// Kolom status/response milik ADVOKESMA; senat_note milik Senat.
		if in.Body.Status != nil && !isAdvokesma {
			return nil, huma.Error403Forbidden("hanya ADVOKESMA yang boleh mengubah status")
		}
		if in.Body.Response != nil && !isAdvokesma {
			return nil, huma.Error403Forbidden("hanya ADVOKESMA yang boleh mengisi tanggapan")
		}
		if in.Body.SenatNote != nil && !isSenat {
			return nil, huma.Error403Forbidden("hanya Senat yang boleh mengisi catatan")
		}

		patch := store.AspirasiPatch{
			Status:     in.Body.Status,
			Response:   in.Body.Response,
			AssignedTo: in.Body.AssignedTo,
			SenatNote:  in.Body.SenatNote,
		}
		if patch == (store.AspirasiPatch{}) {
			return nil, huma.Error400BadRequest("tidak ada field yang diubah")
		}

		a, err := store.UpdateAspirasi(ctx, d.Pool, id, patch)
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error404NotFound("aspirasi tidak ditemukan")
		}
		if err != nil {
			return nil, err
		}

		out := &aspirasiUpdateOutput{}
		out.Body.Data = *a
		return out, nil
	})
}
