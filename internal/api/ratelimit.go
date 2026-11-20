package api

import (
	"context"
	"net"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

// ipKey menampung RemoteAddr request. Huma tidak meneruskan huma.Context ke
// handler, jadi alamatnya dititipkan lewat middleware.
type ipKey struct{}

// withClientIP membuang port dari RemoteAddr. Tanpa ini setiap koneksi jadi
// key baru dan rate limit tidak berfungsi.
func withClientIP(ctx huma.Context, next func(huma.Context)) {
	ip := ctx.RemoteAddr()
	if host, _, err := net.SplitHostPort(ip); err == nil {
		ip = host
	}
	next(huma.WithValue(ctx, ipKey{}, ip))
}

func clientIP(ctx context.Context) string {
	ip, _ := ctx.Value(ipKey{}).(string)
	return ip
}

// rateLimiter: penghitung sederhana per IP dengan jendela waktu tetap.
// Cukup untuk satu proses. Kalau nanti jalan >1 replika, pindah ke Redis.
type rateLimiter struct {
	mu     sync.Mutex
	hits   map[string][]time.Time
	limit  int
	window time.Duration
	maxKey int
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{
		hits:   map[string][]time.Time{},
		limit:  limit,
		window: window,
		maxKey: 1024,
	}
}

// Allow mengembalikan false kalau IP sudah melewati batas.
func (r *rateLimiter) Allow(ip string) bool {
	now := time.Now()
	cutoff := now.Add(-r.window)

	r.mu.Lock()
	defer r.mu.Unlock()

	// Buang entri basi supaya map tidak tumbuh tanpa batas.
	if len(r.hits) > r.maxKey {
		for k, v := range r.hits {
			if len(v) == 0 || v[len(v)-1].Before(cutoff) {
				delete(r.hits, k)
			}
		}
	}

	kept := r.hits[ip][:0]
	for _, t := range r.hits[ip] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}

	if len(kept) >= r.limit {
		r.hits[ip] = kept
		return false
	}

	r.hits[ip] = append(kept, now)
	return true
}

// loginLimiter membatasi percobaan login per IP. Tanpa ini akun bisa
// di-brute force tanpa hambatan.
var loginLimiter = newRateLimiter(5, time.Minute)

// aspirasiLimiter membatasi kiriman aspirasi anonim per IP.
var aspirasiLimiter = newRateLimiter(3, time.Minute)
