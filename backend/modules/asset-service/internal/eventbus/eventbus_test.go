package eventbus

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/segmentio/kafka-go"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), "postgres://platform:platform@localhost:5432/asset_service_test?sslmode=disable")
	if err == nil {
		err = pool.Ping(context.Background())
	}
	if err != nil {
		t.Skipf("asset_service_test tidak tersedia: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// Kafka mati: event TIDAK hilang. Ia menunggu di outbox, dicoba ulang, dan
// terkirim begitu Kafka kembali.
func TestOutbox_EventSurvivesKafkaOutage(t *testing.T) {
	oldInterval, oldMax := relayInterval, relayMaxBackoff
	relayInterval, relayMaxBackoff = 100*time.Millisecond, 400*time.Millisecond
	t.Cleanup(func() { relayInterval, relayMaxBackoff = oldInterval, oldMax })
	pool := testPool(t)
	ctx := context.Background()
	p := NewPublisher("localhost:1")
	var calls atomic.Int32
	var delivered atomic.Value
	p.send = func(_ context.Context, msgs []kafka.Message) error {
		if calls.Add(1) <= 2 {
			return errors.New("kafka mati")
		}
		for _, m := range msgs {
			if m.Topic == "uji.outbox" {
				delivered.Store(string(m.Value))
			}
		}
		return nil
	}
	p.EnableOutbox(pool)
	t.Cleanup(p.Close)
	if p.pool == nil {
		t.Fatal("outbox tidak aktif")
	}
	_, _ = pool.Exec(ctx, `DELETE FROM event_outbox WHERE topic = 'uji.outbox'`)

	p.Publish("uji.outbox", map[string]string{"k": "v"})

	// Baris tertulis walau Kafka gagal.
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM event_outbox WHERE topic = 'uji.outbox'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("baris outbox = %d (%v), want 1", n, err)
	}

	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		var sent bool
		_ = pool.QueryRow(ctx, `SELECT bool_and(sent_at IS NOT NULL) FROM event_outbox WHERE topic = 'uji.outbox'`).Scan(&sent)
		if sent {
			if got, _ := delivered.Load().(string); got != `{"k":"v"}` {
				t.Fatalf("payload terkirim = %q", got)
			}
			var attempts int
			_ = pool.QueryRow(ctx, `SELECT attempts FROM event_outbox WHERE topic = 'uji.outbox'`).Scan(&attempts)
			if attempts < 1 {
				t.Errorf("attempts = %d, want >= 1 (percobaan gagal harus tercatat)", attempts)
			}
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("event tidak pernah terkirim setelah Kafka kembali (panggilan send: %d)", calls.Load())
}

// Tanpa EnableOutbox perilaku lama tetap: Publish tidak panik dan tidak butuh DB.
func TestPublish_WithoutOutboxAndNilPublisher(t *testing.T) {
	var nilPub *Publisher
	nilPub.Publish("x", 1)
	nilPub.Close()

	p := NewPublisher("localhost:1")
	var called atomic.Bool
	p.send = func(context.Context, []kafka.Message) error { called.Store(true); return errors.New("mati") }
	p.Publish("x", 1)
	time.Sleep(300 * time.Millisecond)
	if !called.Load() {
		t.Error("jalur langsung (tanpa outbox) harus tetap memanggil Kafka")
	}
	p.Close()
}
