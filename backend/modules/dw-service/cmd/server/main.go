package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/enterprise-digital-platform/dw-service/internal/clickhouse"
	"github.com/enterprise-digital-platform/dw-service/internal/config"
	"github.com/enterprise-digital-platform/dw-service/internal/datalake"
	"github.com/enterprise-digital-platform/dw-service/internal/httpapi"
	"github.com/enterprise-digital-platform/dw-service/internal/logging"
	"github.com/enterprise-digital-platform/dw-service/internal/metrics"
	"github.com/enterprise-digital-platform/dw-service/internal/requestid"
	"github.com/enterprise-digital-platform/dw-service/internal/sourcedb"
	"github.com/enterprise-digital-platform/dw-service/internal/streaming"
	"github.com/enterprise-digital-platform/dw-service/internal/tracing"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	logging.Init("dw-service")
	cfg := config.Load()
	ctx := context.Background()

	shutdownTracing := tracing.Init(ctx, "dw-service", cfg.OTLPEndpoint)
	defer shutdownTracing(context.Background())

	sources, err := sourcedb.Connect(ctx, sourcedb.URLs{
		Finance:    cfg.FinanceDatabaseURL,
		Sales:      cfg.SalesDatabaseURL,
		Warehouse:  cfg.WarehouseDatabaseURL,
		HR:         cfg.HRDatabaseURL,
		Purchasing: cfg.PurchasingDatabaseURL,
		Production: cfg.ProductionDatabaseURL,
		QC:         cfg.QCDatabaseURL,
		Asset:      cfg.AssetDatabaseURL,
		IoT:        cfg.IoTDatabaseURL,
		CRM:        cfg.CRMDatabaseURL,
		Ticketing:  cfg.TicketingDatabaseURL,
		Ecommerce:  cfg.EcommerceDatabaseURL,
		Fleet:      cfg.FleetDatabaseURL,
		Project:    cfg.ProjectDatabaseURL,
	})
	if err != nil {
		log.Fatalf("dw-service: connect source databases failed: %v", err)
	}
	defer sources.Close()

	// ClickHouse adalah destinasi utama (bukan side-channel opsional seperti
	// MQTT di iot-service) -- tapi kegagalan konek di awal tetap tidak
	// log.Fatal supaya /health tetap hidup dan bisa diagnosa; ticker/endpoint
	// /sync akan terus gagal dengan error yang jelas sampai ClickHouse naik.
	dest, err := clickhouse.Connect(ctx, cfg.ClickHouseAddr, cfg.ClickHouseUser, cfg.ClickHousePassword, cfg.ClickHouseDatabase)
	if err != nil {
		log.Printf("dw-service: clickhouse connect failed, /sync will fail until it's reachable: %v", err)
	} else if err := dest.EnsureSchema(ctx); err != nil {
		log.Printf("dw-service: clickhouse schema setup failed: %v", err)
	}

	// Data lake (MinIO) adalah side-channel opsional best-effort, sama pola
	// dengan publish Kafka/MQTT di service lain -- ClickHouse tetap
	// destinasi curated utama, jadi kegagalan konek di sini TIDAK
	// menghalangi sync ke ClickHouse sama sekali, hanya melewatkan raw
	// landing zone-nya (lake tetap nil, WriteJSONLines jadi no-op).
	lake, err := datalake.Connect(ctx, cfg.MinIOEndpoint, cfg.MinIOAccessKey, cfg.MinIOSecretKey, cfg.MinIOBucket, cfg.MinIOUseSSL)
	if err != nil {
		log.Printf("dw-service: minio connect failed, raw data lake writes will be skipped: %v", err)
	}

	handler := httpapi.NewHandler(sources, dest, lake)
	handler.SetKafkaBrokers(cfg.KafkaBrokers)

	mux := http.NewServeMux()
	handler.Register(mux)

	if cfg.SyncEnabled && dest != nil {
		go runTicker(ctx, sources, dest, lake, time.Duration(cfg.SyncIntervalSeconds)*time.Second)
	}

	// Build Silver/Gold + rekonsiliasi berkala. Butuh lake DAN ClickHouse; tanpa
	// salah satunya tidak ada yang bisa dibandingkan.
	if cfg.LakeBuildSeconds > 0 && dest != nil && lake != nil {
		go runLakeTicker(ctx, sources, dest, lake, time.Duration(cfg.LakeBuildSeconds)*time.Second)
	}

	if cfg.StreamingEnabled {
		streaming.Start(ctx, cfg.KafkaBrokers, cfg.KafkaGroupID, sources, dest, lake)
	}

	var topHandler http.Handler = metrics.Middleware(mux)
	topHandler = requestid.Middleware(topHandler)
	topHandler = otelhttp.NewHandler(topHandler, "dw-service")

	log.Printf("dw-service listening on :%s", cfg.Port)
	if err := (&http.Server{Addr: ":" + cfg.Port, Handler: topHandler, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}).ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func runTicker(ctx context.Context, sources *sourcedb.Pools, dest *clickhouse.Client, lake *datalake.Client, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		results := httpapi.RunSync(ctx, sources, dest, lake)
		for _, r := range results {
			if r.Error != "" {
				log.Printf("dw-service: sync %s failed: %s", r.Fact, r.Error)
			} else if r.Rows > 0 {
				log.Printf("dw-service: synced %d rows into %s", r.Rows, r.Fact)
			}
		}
	}
}

// runLakeTicker menjalankan httpapi.RunLakeCycle tiap interval. Putaran pertama
// menunggu satu interval penuh (bukan langsung saat start) supaya start ulang
// service tidak memicu pembacaan seluruh Bronze; kalau perlu segera, panggil
// POST /api/dw/lake/build.
func runLakeTicker(ctx context.Context, sources *sourcedb.Pools, dest *clickhouse.Client, lake *datalake.Client, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	prev := map[string]string{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		var lines []string
		lines, prev = httpapi.RunLakeCycle(ctx, sources, dest, lake, prev)
		for _, l := range lines {
			log.Printf("dw-service: %s", l)
		}
	}
}
