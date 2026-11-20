package api

import "testing"

// NewMeta menentukan total_pages yang dilihat klien. Salah pembulatan =
// halaman terakhir kosong atau data terpotong, jadi batasnya diuji.
func TestNewMeta(t *testing.T) {
	cases := []struct {
		nama       string
		total      int64
		page       int
		limit      int
		wantPages  int64
		wantLimit  int
	}{
		{"kosong", 0, 1, 25, 0, 25},
		{"pas satu halaman", 25, 1, 25, 1, 25},
		{"sisa satu baris", 26, 1, 25, 2, 25},
		{"dua halaman penuh", 50, 2, 25, 2, 25},
		{"tiga halaman", 51, 3, 25, 3, 25},
		{"limit 0 jatuh ke 25", 26, 1, 0, 2, 25},
		{"limit negatif jatuh ke 25", 26, 1, -5, 2, 25},
		{"limit 100", 250, 3, 100, 3, 100},
	}

	for _, c := range cases {
		t.Run(c.nama, func(t *testing.T) {
			got := NewMeta(c.total, c.page, c.limit)

			if got.TotalPages != c.wantPages {
				t.Errorf("TotalPages = %d, mau %d", got.TotalPages, c.wantPages)
			}
			if got.Limit != c.wantLimit {
				t.Errorf("Limit = %d, mau %d", got.Limit, c.wantLimit)
			}
			if got.Total != c.total {
				t.Errorf("Total = %d, mau %d", got.Total, c.total)
			}
			if got.Page != c.page {
				t.Errorf("Page = %d, mau %d", got.Page, c.page)
			}
		})
	}
}

// Offset salah = query mengambil baris yang salah, tanpa error apa pun.
func TestPageInputOffset(t *testing.T) {
	cases := []struct {
		nama  string
		input PageInput
		want  int
	}{
		{"halaman pertama", PageInput{Page: 1, Limit: 25}, 0},
		{"halaman ketiga", PageInput{Page: 3, Limit: 25}, 50},
		{"limit 100", PageInput{Page: 2, Limit: 100}, 100},
	}

	for _, c := range cases {
		t.Run(c.nama, func(t *testing.T) {
			if got := c.input.Offset(); got != c.want {
				t.Fatalf("Offset() = %d, mau %d", got, c.want)
			}
		})
	}
}
