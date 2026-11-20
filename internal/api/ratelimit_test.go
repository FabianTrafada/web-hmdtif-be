package api

import (
	"testing"
	"time"
)

// Limiter adalah satu-satunya penghalang brute force login. Batasnya harus
// tepat: satu request lebih awal berarti login bisa ditebak tanpa henti,
// satu lebih lambat berarti pengguna sah ikut terblokir.
func TestRateLimiterStopsAtLimit(t *testing.T) {
	const limit = 5
	r := newRateLimiter(limit, time.Minute)

	for i := 1; i <= limit; i++ {
		if !r.Allow("10.0.0.1") {
			t.Fatalf("percobaan ke-%d ditolak, padahal batasnya %d", i, limit)
		}
	}

	if r.Allow("10.0.0.1") {
		t.Fatalf("percobaan ke-%d seharusnya ditolak", limit+1)
	}
}

// Bucket per IP: satu penyerang tidak boleh menghabiskan jatah IP lain.
func TestRateLimiterIsolatesIPs(t *testing.T) {
	r := newRateLimiter(1, time.Minute)

	if !r.Allow("10.0.0.1") {
		t.Fatal("IP pertama seharusnya boleh")
	}
	if r.Allow("10.0.0.1") {
		t.Fatal("IP pertama seharusnya sudah kena batas")
	}
	if !r.Allow("10.0.0.2") {
		t.Fatal("IP lain seharusnya punya jatah sendiri")
	}
}

// Jendela harus bergeser: kalau tidak, pengguna sah terkunci selamanya
// setelah sekali gagal.
func TestRateLimiterRecoversAfterWindow(t *testing.T) {
	r := newRateLimiter(1, 30*time.Millisecond)

	if !r.Allow("10.0.0.1") {
		t.Fatal("percobaan pertama seharusnya boleh")
	}
	if r.Allow("10.0.0.1") {
		t.Fatal("percobaan kedua seharusnya ditolak")
	}

	time.Sleep(60 * time.Millisecond)

	if !r.Allow("10.0.0.1") {
		t.Fatal("setelah jendela lewat, percobaan seharusnya boleh lagi")
	}
}
