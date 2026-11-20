package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// CanWrite adalah satu-satunya sumber izin tulis. Bug di sini = lubang
// keamanan, jadi matriksnya diuji lengkap: admin, capability, dan jalur
// "dept sendiri" yang dipakai modul B untuk tabel tanpa capability.
func TestCanWrite(t *testing.T) {
	deptInfokom := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	deptPsdm := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	admin := &User{ID: uuid.New(), DeptSlug: "pit", IsAdmin: true}
	stafInfokom := &User{ID: uuid.New(), DeptSlug: "infokom", DeptID: &deptInfokom}
	stafPsdm := &User{ID: uuid.New(), DeptSlug: "psdm", DeptID: &deptPsdm}
	stafAdvokesma := &User{ID: uuid.New(), DeptSlug: "advokesma"}
	tanpaDept := &User{ID: uuid.New()}

	cases := []struct {
		nama     string
		user     *User
		resource string
		rowDept  *uuid.UUID
		want     bool
	}{
		{"user nil ditolak", nil, "news", nil, false},
		{"admin boleh resource apa pun", admin, "news", nil, true},
		{"admin boleh resource tak dikenal", admin, "tidak-ada", nil, true},

		{"infokom menulis news", stafInfokom, "news", nil, true},
		{"psdm tidak menulis news", stafPsdm, "news", nil, false},
		{"infokom menulis files", stafInfokom, "files", nil, true},
		{"advokesma tidak menulis files", stafAdvokesma, "files", nil, false},
		{"advokesma menulis aspirasi", stafAdvokesma, "aspirasi", nil, true},
		{"psdm tidak menulis aspirasi", stafPsdm, "aspirasi", nil, false},
		{"resource tak dikenal ditolak", stafPsdm, "tidak-ada", nil, false},

		// Jalur "dept sendiri": dipakai modul B (resource "departments" tidak
		// punya entri capability).
		{"baris milik departemen sendiri", stafPsdm, "departments", &deptPsdm, true},
		{"baris milik departemen lain", stafPsdm, "departments", &deptInfokom, false},
		{"user tanpa dept tidak boleh baris dept", tanpaDept, "departments", &deptPsdm, false},
		{"baris tanpa dept tidak cocok", stafPsdm, "departments", nil, false},
	}

	for _, c := range cases {
		t.Run(c.nama, func(t *testing.T) {
			if got := CanWrite(c.user, c.resource, c.rowDept); got != c.want {
				t.Fatalf("CanWrite(resource=%q, rowDept=%v) = %v, mau %v", c.resource, c.rowDept, got, c.want)
			}
		})
	}
}

func TestIsMember(t *testing.T) {
	admin := &User{DeptSlug: "pit", IsAdmin: true}
	advokesma := &User{DeptSlug: "advokesma"}
	psdm := &User{DeptSlug: "psdm"}

	cases := []struct {
		nama  string
		user  *User
		slugs []string
		want  bool
	}{
		{"user nil ditolak", nil, []string{"advokesma"}, false},
		{"admin selalu boleh", admin, []string{"advokesma", "senat"}, true},
		{"departemen terdaftar boleh", advokesma, []string{"advokesma", "senat"}, true},
		{"departemen lain ditolak", psdm, []string{"advokesma", "senat"}, false},
		{"daftar kosong ditolak", psdm, nil, false},
	}

	for _, c := range cases {
		t.Run(c.nama, func(t *testing.T) {
			if got := IsMember(c.user, c.slugs...); got != c.want {
				t.Fatalf("IsMember(%v) = %v, mau %v", c.slugs, got, c.want)
			}
		})
	}
}

// Token yang terbit harus memuat identitas yang sama persis, termasuk
// department. Kalau dept_id hilang, semua pengecekan izin per departemen
// ikut gagal.
func TestMintParseRoundTrip(t *testing.T) {
	t.Setenv("JWT_SECRET", "rahasia-uji")

	dept := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	id := uuid.MustParse("44444444-4444-4444-4444-444444444444")

	cases := []struct {
		nama string
		in   *User
	}{
		{"lengkap dengan departemen", &User{
			ID: id, Email: "infokom@hmdtif.test", Name: "Staf INFOKOM",
			DeptID: &dept, DeptSlug: "infokom", IsAdmin: false,
		}},
		{"admin tanpa departemen", &User{
			ID: id, Email: "ketua@hmdtif.test", Name: "Ketua", IsAdmin: true,
		}},
	}

	for _, c := range cases {
		t.Run(c.nama, func(t *testing.T) {
			tok, err := Mint(c.in)
			if err != nil {
				t.Fatalf("Mint: %v", err)
			}

			out, err := Parse(tok)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}

			if out.ID != c.in.ID {
				t.Errorf("ID = %v, mau %v", out.ID, c.in.ID)
			}
			if out.Email != c.in.Email {
				t.Errorf("Email = %q, mau %q", out.Email, c.in.Email)
			}
			if out.Name != c.in.Name {
				t.Errorf("Name = %q, mau %q", out.Name, c.in.Name)
			}
			if out.DeptSlug != c.in.DeptSlug {
				t.Errorf("DeptSlug = %q, mau %q", out.DeptSlug, c.in.DeptSlug)
			}
			if out.IsAdmin != c.in.IsAdmin {
				t.Errorf("IsAdmin = %v, mau %v", out.IsAdmin, c.in.IsAdmin)
			}
			switch {
			case c.in.DeptID == nil && out.DeptID != nil:
				t.Errorf("DeptID = %v, mau nil", *out.DeptID)
			case c.in.DeptID != nil && out.DeptID == nil:
				t.Errorf("DeptID = nil, mau %v", *c.in.DeptID)
			case c.in.DeptID != nil && *out.DeptID != *c.in.DeptID:
				t.Errorf("DeptID = %v, mau %v", *out.DeptID, *c.in.DeptID)
			}
		})
	}
}

// Setiap token yang tidak bisa dipercaya harus jadi ErrBadSession, bukan
// panik dan bukan diterima diam-diam.
func TestParseRejectsBadTokens(t *testing.T) {
	t.Setenv("JWT_SECRET", "rahasia-uji")

	valid, err := Mint(&User{ID: uuid.New(), Email: "a@b.test", Name: "A"})
	if err != nil {
		t.Fatalf("Mint: %v", err)
	}

	// Token kedaluwarsa, ditandatangani dengan secret yang benar.
	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	}).SignedString([]byte("rahasia-uji"))
	if err != nil {
		t.Fatalf("membuat token kedaluwarsa: %v", err)
	}

	// Token "alg: none": serangan klasik yang harus ditolak keyfunc.
	unsigned, err := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
		"sub": uuid.NewString(),
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("membuat token unsigned: %v", err)
	}

	cases := []struct {
		nama  string
		token string
	}{
		{"kosong", ""},
		{"bukan JWT", "bukan-sebuah-token"},
		{"diubah di ujung", valid[:len(valid)-1] + "X"},
		{"kedaluwarsa", expired},
		{"alg none", unsigned},
	}

	for _, c := range cases {
		t.Run(c.nama, func(t *testing.T) {
			if _, err := Parse(c.token); !errors.Is(err, ErrBadSession) {
				t.Fatalf("Parse = %v, mau ErrBadSession", err)
			}
		})
	}

	t.Run("secret berbeda", func(t *testing.T) {
		t.Setenv("JWT_SECRET", "secret-lain")
		if _, err := Parse(valid); !errors.Is(err, ErrBadSession) {
			t.Fatalf("Parse = %v, mau ErrBadSession", err)
		}
	})
}

// Endpoint yang butuh login bergantung pada MustUser untuk menolak request
// tanpa sesi. Kalau ini lolos, semua handler terlindungi jadi terbuka.
func TestMustUserWithoutSession(t *testing.T) {
	if _, err := MustUser(t.Context()); !errors.Is(err, ErrNoSession) {
		t.Fatalf("MustUser(context kosong) = %v, mau ErrNoSession", err)
	}
}
