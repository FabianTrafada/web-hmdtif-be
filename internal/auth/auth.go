package auth

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const CookieName = "session"

const (
	CookiePath = "/"
	CookieTTL  = 8 * time.Hour
)

var (
	ErrNoSession  = errors.New("sesi tidak ditemukan")
	ErrBadSession = errors.New("sesi tidak valid")
)

// User adalah identitas yang ditempelkan ke context oleh AttachUser.
type User struct {
	ID       uuid.UUID
	Email    string
	Name     string
	DeptID   *uuid.UUID
	DeptSlug string
	IsAdmin  bool
}

type claims struct {
	Email    string  `json:"email"`
	Name     string  `json:"name"`
	DeptID   *string `json:"dept_id"`
	DeptSlug string  `json:"dept_slug"`
	IsAdmin  bool    `json:"is_admin"`
	jwt.RegisteredClaims
}

// secret membaca JWT_SECRET. Kalau kosong, proses berhenti: token yang
// ditandatangani dengan nilai default yang diketahui publik sama saja dengan
// tidak ada autentikasi.
func secret() []byte {
	s := os.Getenv("JWT_SECRET")
	if s == "" {
		panic("JWT_SECRET kosong: set di .env / environment sebelum menjalankan server")
	}
	return []byte(s)
}

// Mint membuat token untuk user. Dipakai endpoint login dan cmd/token.
func Mint(u *User) (string, error) {
	c := claims{
		Email:    u.Email,
		Name:     u.Name,
		DeptSlug: u.DeptSlug,
		IsAdmin:  u.IsAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID.String(),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(CookieTTL)),
		},
	}
	if u.DeptID != nil {
		s := u.DeptID.String()
		c.DeptID = &s
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(secret())
}

// Parse memverifikasi token dan mengembalikan user.
func Parse(token string) (*User, error) {
	var c claims
	parsed, err := jwt.ParseWithClaims(token, &c, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrBadSession
		}
		return secret(), nil
	})
	if err != nil || !parsed.Valid {
		return nil, ErrBadSession
	}

	id, err := uuid.Parse(c.Subject)
	if err != nil {
		return nil, ErrBadSession
	}

	u := &User{
		ID:       id,
		Email:    c.Email,
		Name:     c.Name,
		DeptSlug: c.DeptSlug,
		IsAdmin:  c.IsAdmin,
	}
	if c.DeptID != nil {
		if d, err := uuid.Parse(*c.DeptID); err == nil {
			u.DeptID = &d
		}
	}
	return u, nil
}

type ctxKey struct{}

// FromContext mengambil user yang sudah diverifikasi middleware.
func FromContext(ctx context.Context) (*User, bool) {
	u, ok := ctx.Value(ctxKey{}).(*User)
	return u, ok && u != nil
}

// MustUser dipakai handler yang wajib login.
func MustUser(ctx context.Context) (*User, error) {
	u, ok := FromContext(ctx)
	if !ok {
		return nil, ErrNoSession
	}
	return u, nil
}

// writeCapability: resource -> daftar slug departemen yang boleh menulis.
// Ini satu-satunya sumber izin. Ubah di sini, bukan di handler.
var writeCapability = map[string][]string{
	"news":     {"infokom"},
	"files":    {"infokom", "psdm", "bisnis", "pit"},
	"aspirasi": {"advokesma", "senat"},
	"links":    {"bisnis", "pit"},
}

// CanWrite menjawab: boleh tidak user ini menulis resource tersebut.
// rowDeptID adalah department_id baris yang disentuh (nil kalau tidak ada).
func CanWrite(u *User, resource string, rowDeptID *uuid.UUID) bool {
	if u == nil {
		return false
	}
	if u.IsAdmin {
		return true
	}
	for _, slug := range writeCapability[resource] {
		if u.DeptSlug == slug {
			return true
		}
	}
	return u.DeptID != nil && rowDeptID != nil && *u.DeptID == *rowDeptID
}

// IsMember: user boleh membaca data admin kalau admin, atau departemennya
// termasuk daftar.
func IsMember(u *User, slugs ...string) bool {
	if u == nil {
		return false
	}
	if u.IsAdmin {
		return true
	}
	for _, s := range slugs {
		if u.DeptSlug == s {
			return true
		}
	}
	return false
}
