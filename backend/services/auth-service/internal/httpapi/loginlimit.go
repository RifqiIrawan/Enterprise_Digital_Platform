package httpapi

import (
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	maxLoginFailures = 10
	loginWindow      = 15 * time.Minute
)

// loginLimiter menghitung login gagal per email dalam jendela tetap. Per email,
// bukan per IP: di belakang gateway semua permintaan datang dari satu alamat.
//
// shortcut: hitungan ada di memori satu proses, hilang saat restart dan tidak
// dibagi antar replika; pindahkan ke tabel/Redis bila auth-service dijalankan
// lebih dari satu replika.
type loginLimiter struct {
	mu       sync.Mutex
	failures map[string]loginFailures
}

type loginFailures struct {
	count int
	since time.Time
}

func newLoginLimiter() *loginLimiter { return &loginLimiter{failures: map[string]loginFailures{}} }

// blocked: true bila email ini sudah terlalu sering gagal di jendela berjalan.
func (l *loginLimiter) blocked(email string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	f, ok := l.failures[email]
	if ok && now.Sub(f.since) > loginWindow {
		delete(l.failures, email)
		return false
	}
	return ok && f.count >= maxLoginFailures
}

func (l *loginLimiter) fail(email string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	f, ok := l.failures[email]
	if !ok || now.Sub(f.since) > loginWindow {
		f = loginFailures{since: now}
	}
	f.count++
	l.failures[email] = f
	// Batasi ukuran: email acak dari penyerang tidak boleh menumbuhkan peta tanpa batas.
	if len(l.failures) > 10000 {
		for k, v := range l.failures {
			if now.Sub(v.since) > loginWindow {
				delete(l.failures, k)
			}
		}
	}
}

func (l *loginLimiter) reset(email string) {
	l.mu.Lock()
	delete(l.failures, email)
	l.mu.Unlock()
}

// dummyHash dipakai untuk email yang tidak terdaftar supaya waktu jawabannya
// sama dengan email terdaftar yang passwordnya salah.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)
