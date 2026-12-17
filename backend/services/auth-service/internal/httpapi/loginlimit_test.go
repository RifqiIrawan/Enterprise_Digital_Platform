package httpapi

import (
	"testing"
	"time"
)

func TestLoginLimiter(t *testing.T) {
	l := newLoginLimiter()
	now := time.Now()
	for i := 0; i < maxLoginFailures; i++ {
		if l.blocked("a@x", now) {
			t.Fatalf("diblokir terlalu dini pada percobaan %d", i)
		}
		l.fail("a@x", now)
	}
	if !l.blocked("a@x", now) {
		t.Error("harus diblokir setelah batas")
	}
	if l.blocked("b@x", now) {
		t.Error("email lain tidak boleh ikut diblokir")
	}
	if l.blocked("a@x", now.Add(loginWindow+time.Second)) {
		t.Error("blokir harus berakhir setelah jendela")
	}
	l.fail("c@x", now)
	l.reset("c@x")
	if len(l.failures) > 1 {
		t.Errorf("reset harus menghapus entri: %v", l.failures)
	}
}
