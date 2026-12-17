package eventbus

import (
	"context"
	"encoding/json"
	"log"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/segmentio/kafka-go"
)

// publishFailures menghitung event yang TIDAK sampai ke Kafka. Publish sengaja
// best-effort (request HTTP tidak boleh gagal karena Kafka), jadi tanpa angka ini
// jejak audit bisa hilang tanpa ada yang tahu.
var publishFailures = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "eventbus_publish_failures_total",
	Help: "Events that failed to publish to Kafka",
}, []string{"topic"})

// Publisher mempublikasikan event ke Kafka secara best-effort: kegagalan
// (mis. Kafka belum jalan di lokal) hanya dicatat ke log, tidak pernah
// menggagalkan request HTTP yang memicunya.
type Publisher struct {
	writer *kafka.Writer
}

func NewPublisher(brokers string) *Publisher {
	return &Publisher{
		writer: &kafka.Writer{
			Addr:                   kafka.TCP(strings.Split(brokers, ",")...),
			Balancer:               &kafka.LeastBytes{},
			AllowAutoTopicCreation: true,
			WriteTimeout:           3 * time.Second,
			BatchTimeout:           50 * time.Millisecond,
		},
	}
}

func (p *Publisher) Publish(topic string, event any) {
	if p == nil || p.writer == nil {
		return
	}
	data, err := json.Marshal(event)
	if err != nil {
		publishFailures.WithLabelValues(topic).Inc()
		log.Printf("eventbus: marshal error for topic %s: %v", topic, err)
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := p.writer.WriteMessages(ctx, kafka.Message{Topic: topic, Value: data}); err != nil {
			publishFailures.WithLabelValues(topic).Inc()
			log.Printf("eventbus: publish to %s failed (continuing without it): %v", topic, err)
		}
	}()
}

func (p *Publisher) Close() {
	if p != nil && p.writer != nil {
		_ = p.writer.Close()
	}
}
