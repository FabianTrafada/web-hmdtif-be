package store

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

// slugify menentukan URL berita, dan slug adalah UNIQUE di database. Kalau
// normalisasinya berubah, tautan lama mati dan insert bisa bertabrakan.
func TestSlugify(t *testing.T) {
	cases := []struct {
		nama string
		in   string
		want string
	}{
		{"judul biasa", "Hello World", "hello-world"},
		{"huruf besar dan angka", "INTRIVIA 2026 Sambut Mahasiswa", "intrivia-2026-sambut-mahasiswa"},
		{"tanda baca di ujung", "Halo, Dunia!", "halo-dunia"},
		{"pemisah berulang dipotong", "a--b", "a-b"},
		{"garis di ujung dibuang", "--x--", "x"},
		{"spasi berlebih", "   ", "berita"},
		{"string kosong", "", "berita"},
		{"simbol saja", "!!!", "berita"},
	}

	for _, c := range cases {
		t.Run(c.nama, func(t *testing.T) {
			if got := slugify(c.in); got != c.want {
				t.Fatalf("slugify(%q) = %q, mau %q", c.in, got, c.want)
			}
		})
	}
}

// Kandidat dipakai saat slug bentrok. Salah penomoran = percobaan ulang
// menabrak baris yang sama terus.
func TestSlugCandidate(t *testing.T) {
	cases := []struct {
		attempt int
		want    string
	}{
		{1, "berita"},
		{2, "berita-2"},
		{3, "berita-3"},
		{20, "berita-20"},
	}

	for _, c := range cases {
		if got := slugCandidate("berita", c.attempt); got != c.want {
			t.Errorf("slugCandidate(attempt=%d) = %q, mau %q", c.attempt, got, c.want)
		}
	}
}

// Hanya pelanggaran UNIQUE yang boleh memicu percobaan slug ulang. Kalau
// kode lain ikut dianggap bentrok, error database asli tertutup.
func TestIsUniqueViolation(t *testing.T) {
	cases := []struct {
		nama string
		err  error
		want bool
	}{
		{"unique violation", &pgconn.PgError{Code: "23505"}, true},
		{"foreign key", &pgconn.PgError{Code: "23503"}, false},
		{"not null", &pgconn.PgError{Code: "23502"}, false},
		{"error biasa", errors.New("boom"), false},
		{"nil", nil, false},
		{"dibungkus", errors.Join(errors.New("konteks"), &pgconn.PgError{Code: "23505"}), true},
	}

	for _, c := range cases {
		t.Run(c.nama, func(t *testing.T) {
			if got := isUniqueViolation(c.err); got != c.want {
				t.Fatalf("isUniqueViolation(%v) = %v, mau %v", c.err, got, c.want)
			}
		})
	}
}
