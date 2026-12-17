package httpapi

import (
	"math"
	"math/rand"
	"testing"
)

func TestAmountsEqual(t *testing.T) {
	cases := []struct {
		name string
		a, b float64
		want bool
	}{
		{"identical", 100.00, 100.00, true},
		{"within epsilon", 100.004, 100.00, true},
		{"just outside epsilon", 100.02, 100.00, false},
		{"negative diff within epsilon", 100.00, 100.004, true},
		{"zero vs zero", 0, 0, true},
		{"far apart", 100.00, 50.00, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := amountsEqual(tc.a, tc.b)
			if got != tc.want {
				t.Errorf("amountsEqual(%v, %v) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

// Selisih satu sen harus selalu ditolak, berapa pun besar angkanya; toleransi
// float yang longgar pernah meloloskan sebagian di antaranya.
func TestAmountsEqual_OneCentIsNeverEqual(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 20000; i++ {
		cents := r.Int63n(100_000_000_000) // sampai Rp 1 miliar
		a := float64(cents) / 100
		b := float64(cents+1) / 100
		if amountsEqual(a, b) {
			t.Fatalf("%.2f dan %.2f dianggap sama", a, b)
		}
		if !amountsEqual(a, float64(cents)/100) {
			t.Fatalf("%.2f tidak sama dengan dirinya sendiri", a)
		}
	}
}

// Jumlah ribuan baris yang dijumlahkan dengan float64 tetap sama persis dengan
// jumlah dalam sen setelah dibulatkan -- dasar jurnal yang seimbang.
func TestSummedFloatLinesMatchIntegerCents(t *testing.T) {
	r := rand.New(rand.NewSource(2))
	var cents int64
	var sum float64
	for i := 0; i < 5000; i++ {
		c := r.Int63n(10_000_000) + 1
		cents += c
		sum += float64(c) / 100
	}
	if got := math.Round(sum * 100); int64(got) != cents {
		t.Fatalf("jumlah float = %.0f sen, jumlah sebenarnya %d sen", got, cents)
	}
	if !amountsEqual(sum, float64(cents)/100) {
		t.Fatalf("jumlah float %.6f dianggap beda dari %d sen", sum, cents)
	}
}
