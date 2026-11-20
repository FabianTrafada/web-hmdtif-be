package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/FabianTrafada/web-hmdtif-be/internal/auth"
	"github.com/FabianTrafada/web-hmdtif-be/internal/store"
)

// sessionUser adalah bentuk user yang dikirim ke klien.
type sessionUser struct {
	ID       string `json:"id,omitempty"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	DeptSlug string `json:"dept_slug"`
	IsAdmin  bool   `json:"is_admin"`
}

type loginBody struct {
	Email    string `json:"email" format:"email" required:"true"`
	Password string `json:"password" required:"true"`
}

type loginInput struct {
	Body loginBody
}

type loginOutput struct {
	SetCookie string `header:"Set-Cookie"`
	Body      Envelope[sessionUser]
}

type logoutOutput struct {
	SetCookie string `header:"Set-Cookie"`
}

type meOutput struct {
	Body Envelope[sessionUser]
}

func registerAuth(api huma.API, d *Deps, secure bool) {
	huma.Register(api, huma.Operation{
		OperationID: "login",
		Method:      http.MethodPost,
		Path:        "/api/login",
		Tags:        []string{"auth"},
		Summary:     "Masuk dan dapatkan cookie sesi",
	}, func(ctx context.Context, in *loginInput) (*loginOutput, error) {
		// Batasi percobaan per IP supaya akun tidak bisa di-brute force.
		if !loginLimiter.Allow(clientIP(ctx)) {
			return nil, huma.Error429TooManyRequests("terlalu banyak percobaan login, coba lagi nanti")
		}

		u, err := store.Login(ctx, d.Pool, in.Body.Email, in.Body.Password)
		if errors.Is(err, store.ErrInvalidCredentials) {
			return nil, huma.Error401Unauthorized("email atau password salah")
		}
		if err != nil {
			return nil, err
		}

		token, err := auth.Mint(toAuthUser(u))
		if err != nil {
			return nil, err
		}

		out := &loginOutput{}
		out.SetCookie = auth.SetCookieHeader(auth.NewCookie(token, secure))
		out.Body.Data = sessionUser{
			Name:     u.Name,
			Email:    u.Email,
			DeptSlug: u.DeptSlug,
			IsAdmin:  u.IsAdmin,
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "logout",
		Method:        http.MethodPost,
		Path:          "/api/logout",
		Tags:          []string{"auth"},
		Summary:       "Hapus cookie sesi",
		DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, _ *struct{}) (*logoutOutput, error) {
		out := &logoutOutput{}
		out.SetCookie = auth.SetCookieHeader(auth.ClearCookie(secure))
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "me",
		Method:      http.MethodGet,
		Path:        "/api/me",
		Tags:        []string{"auth"},
		Summary:     "User yang sedang login",
		Security:    []map[string][]string{{"session": {}}},
	}, func(ctx context.Context, _ *struct{}) (*meOutput, error) {
		u, err := auth.MustUser(ctx)
		if err != nil {
			return nil, huma.Error401Unauthorized("belum login")
		}

		fresh, err := store.UserByID(ctx, d.Pool, u.ID)
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error401Unauthorized("sesi tidak valid")
		}
		if err != nil {
			return nil, err
		}

		out := &meOutput{}
		out.Body.Data = sessionUser{
			ID:       fresh.ID.String(),
			Name:     fresh.Name,
			Email:    fresh.Email,
			DeptSlug: fresh.DeptSlug,
			IsAdmin:  fresh.IsAdmin,
		}
		return out, nil
	})
}

func toAuthUser(u *store.User) *auth.User {
	return &auth.User{
		ID:       u.ID,
		Email:    u.Email,
		Name:     u.Name,
		DeptID:   u.DeptID,
		DeptSlug: u.DeptSlug,
		IsAdmin:  u.IsAdmin,
	}
}
