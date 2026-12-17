package eventbus

import (
	"context"
	"encoding/json"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/segmentio/kafka-go"
)

// publishFailures menghitung percobaan kirim ke Kafka yang GAGAL. Dengan outbox
// aktif event tidak hilang -- dicoba lagi -- tetapi angkanya tetap berarti:
// Kafka bermasalah dan konsumen (audit-service, dw-service) tertinggal.
var publishFailures = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "eventbus_publish_failures_total",
	Help: "Events that failed to publish to Kafka",
}, []string{"topic"})

// Publisher mengirim event ke Kafka.
//
// Tanpa EnableOutbox: best-effort -- kegagalan hanya dicatat, event hilang.
//
// Dengan EnableOutbox: Publish menulis event ke tabel event_outbox di database
// service ini, dan relay latar belakang mengirimnya ke Kafka dengan percobaan
// ulang sampai berhasil. Kafka mati/restart tidak lagi menghilangkan jejak audit.
//
// Batasnya (jujur): baris outbox ditulis SETELAH transaksi bisnis commit, bukan
// di dalamnya. Event aman dari Kafka yang mati, tetapi service yang crash di
// antara commit bisnis dan penulisan outbox tetap kehilangan event itu. Menutup
// celah terakhir itu berarti memasukkan INSERT outbox ke setiap transaksi bisnis.
// Pengiriman at-least-once: konsumen bisa menerima event yang sama dua kali.
type Publisher struct {
	writer *kafka.Writer

	pool *pgxpool.Pool
	// send ada supaya tes bisa mengganti Kafka.
	send func(ctx context.Context, msgs []kafka.Message) error
	wake chan struct{}
	stop chan struct{}
	done chan struct{}
	once sync.Once
}

func NewPublisher(brokers string) *Publisher {
	p := &Publisher{
		writer: &kafka.Writer{
			Addr:                   kafka.TCP(strings.Split(brokers, ",")...),
			Balancer:               &kafka.LeastBytes{},
			AllowAutoTopicCreation: true,
			WriteTimeout:           3 * time.Second,
			BatchTimeout:           50 * time.Millisecond,
		},
	}
	p.send = func(ctx context.Context, msgs []kafka.Message) error { return p.writer.WriteMessages(ctx, msgs...) }
	return p
}

const createOutboxSQL = `
CREATE TABLE IF NOT EXISTS event_outbox (
    id         BIGSERIAL PRIMARY KEY,
    topic      TEXT NOT NULL,
    payload    BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    sent_at    TIMESTAMPTZ,
    attempts   INTEGER NOT NULL DEFAULT 0,
    last_error TEXT
);
CREATE INDEX IF NOT EXISTS idx_event_outbox_pending ON event_outbox (id) WHERE sent_at IS NULL;`

// EnableOutbox mengaktifkan outbox di database pool. Tabelnya dibuat sendiri
// (idempoten) agar tidak butuh migrasi per service. Bila gagal, Publisher tetap
// pada mode best-effort lama.
func (p *Publisher) EnableOutbox(pool *pgxpool.Pool) {
	if p == nil || p.send == nil || pool == nil || p.pool != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := pool.Exec(ctx, createOutboxSQL); err != nil {
		log.Printf("eventbus: outbox tidak aktif (tabel gagal dibuat): %v", err)
		return
	}
	p.pool = pool
	p.wake = make(chan struct{}, 1)
	p.stop = make(chan struct{})
	p.done = make(chan struct{})
	go p.relay()
}

func (p *Publisher) Publish(topic string, event any) {
	if p == nil || p.send == nil {
		return
	}
	data, err := json.Marshal(event)
	if err != nil {
		publishFailures.WithLabelValues(topic).Inc()
		log.Printf("eventbus: marshal error for topic %s: %v", topic, err)
		return
	}
	if p.pool != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if _, err := p.pool.Exec(ctx, `INSERT INTO event_outbox (topic, payload) VALUES ($1, $2)`, topic, data); err == nil {
			select {
			case p.wake <- struct{}{}:
			default:
			}
			return
		} else {
			log.Printf("eventbus: tulis outbox untuk %s gagal, kirim langsung: %v", topic, err)
		}
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := p.send(ctx, []kafka.Message{{Topic: topic, Value: data}}); err != nil {
			publishFailures.WithLabelValues(topic).Inc()
			log.Printf("eventbus: publish to %s failed (continuing without it): %v", topic, err)
		}
	}()
}

// relayInterval dan relayMaxBackoff variabel hanya agar tes bisa
// mempercepatnya.
var (
	relayInterval   = 5 * time.Second
	relayMaxBackoff = time.Minute
)

const (
	relayBatch      = 100
	outboxRetention = 7 * 24 * time.Hour
)

// relay mengirim baris outbox yang belum terkirim, berurutan. FOR UPDATE SKIP
// LOCKED membuat beberapa replika service tidak mengirim baris yang sama.
func (p *Publisher) relay() {
	defer close(p.done)
	backoff := relayInterval
	var lastCleanup time.Time
	for {
		select {
		case <-p.stop:
			return
		case <-p.wake:
		case <-time.After(backoff):
		}
		sent, err := p.flushOnce()
		switch {
		case err != nil:
			backoff = min(backoff*2, relayMaxBackoff)
		case sent == relayBatch:
			backoff = 0 // masih ada antrean, lanjut segera
		default:
			backoff = relayInterval
		}
		if time.Since(lastCleanup) > time.Hour {
			lastCleanup = time.Now()
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			_, _ = p.pool.Exec(ctx, `DELETE FROM event_outbox WHERE sent_at < now() - make_interval(secs => $1)`, outboxRetention.Seconds())
			cancel()
		}
	}
}

func (p *Publisher) flushOnce() (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `SELECT id, topic, payload FROM event_outbox WHERE sent_at IS NULL ORDER BY id LIMIT $1 FOR UPDATE SKIP LOCKED`, relayBatch)
	if err != nil {
		return 0, err
	}
	var ids []int64
	var msgs []kafka.Message
	for rows.Next() {
		var id int64
		var m kafka.Message
		if err := rows.Scan(&id, &m.Topic, &m.Value); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
		msgs = append(msgs, m)
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(ids) == 0 {
		return 0, err
	}

	sendCtx, sendCancel := context.WithTimeout(ctx, 10*time.Second)
	defer sendCancel()
	if err := p.send(sendCtx, msgs); err != nil {
		for _, m := range msgs {
			publishFailures.WithLabelValues(m.Topic).Inc()
		}
		log.Printf("eventbus: relay %d event gagal, dicoba lagi: %v", len(msgs), err)
		_, _ = tx.Exec(ctx, `UPDATE event_outbox SET attempts = attempts + 1, last_error = $2 WHERE id = ANY($1)`, ids, err.Error())
		_ = tx.Commit(ctx)
		return 0, err
	}
	if _, err := tx.Exec(ctx, `UPDATE event_outbox SET sent_at = now() WHERE id = ANY($1)`, ids); err != nil {
		return 0, err
	}
	return len(ids), tx.Commit(ctx)
}

func (p *Publisher) Close() {
	if p == nil {
		return
	}
	p.once.Do(func() {
		if p.stop != nil {
			close(p.stop)
			<-p.done
		}
		if p.writer != nil {
			_ = p.writer.Close()
		}
	})
}
