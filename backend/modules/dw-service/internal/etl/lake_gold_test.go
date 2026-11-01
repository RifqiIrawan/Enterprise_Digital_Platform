package etl

import (
	"context"
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	ch "github.com/enterprise-digital-platform/dw-service/internal/clickhouse"
	"github.com/enterprise-digital-platform/dw-service/internal/datalake"
)

func testLake(t *testing.T) *datalake.Client {
	t.Helper()
	lake, err := datalake.Connect(context.Background(), getEnv("DW_TEST_MINIO_ENDPOINT", "localhost:9004"),
		getEnv("DW_TEST_MINIO_ACCESS_KEY", "minioadmin"),
		getEnv("DW_TEST_MINIO_SECRET_KEY", "minioadmin"),
		getEnv("DW_TEST_MINIO_BUCKET", "dw-lake-test"), false)
	if err != nil {
		t.Skipf("SKIP: lake tests need a local MinIO: %v", err)
	}
	return lake
}

// TestSilverFactsCoverEveryFact mengunci daftar fact Silver ke daftar fact
// ETL: fact baru yang lupa didaftarkan ke Silver akan diam-diam tidak pernah
// dibersihkan, dan Gold yang dibangun di atasnya tidak akan menyadarinya.
func TestSilverFactsCoverEveryFact(t *testing.T) {
	for _, f := range []string{
		assetSourceTable, crmSourceTable, ecommerceSourceTable, financeSourceTable,
		fleetSourceTable, hrSourceTable, hrLeaveSourceTable, hrKPISourceTable,
		inventorySourceTable, iotSourceTable, productionSourceTable,
		productionOEESourceTable, productionDowntimeSourceTable, projectSourceTable, purchasingSourceTable,
		qcSourceTable, salesSourceTable, ticketingSourceTable,
	} {
		if _, ok := datalake.SilverFacts[f]; !ok {
			t.Errorf("fact ETL %q belum terdaftar di datalake.SilverFacts", f)
		}
	}
	if len(datalake.SilverFacts) != 18 {
		t.Errorf("SilverFacts punya %d fact, ETL punya 18", len(datalake.SilverFacts))
	}
}

// TestGold_AgreesWithClickHouse adalah bukti bahwa dua jalur ke angka yang
// sama tidak berselisih: Bronze -> Silver -> Gold di MinIO, dan
// fact table -> query ClickHouse. Datanya sengaja memuat semua hal yang
// membuat keduanya mudah berbeda: satu baris ditulis dua kali dengan status
// berubah (DRAFT -> POSTED, CONFIRMED -> CANCELLED), baris DRAFT yang tidak
// boleh dihitung, dan akun non-REVENUE/EXPENSE.
func TestGold_AgreesWithClickHouse(t *testing.T) {
	ctx := context.Background()
	lake := testLake(t)

	companyID := uuid.New()
	date := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	v1 := time.Now().Add(-time.Hour)
	v2 := time.Now()

	fin := func(status, typ string, id uuid.UUID, debit, credit float64) ch.FinanceJournalLineRow {
		return ch.FinanceJournalLineRow{
			LineID: id, JournalID: uuid.New(), CompanyID: companyID, EntryNumber: "JE-GOLD",
			EntryDate: date, Period: "2026-06", ReferenceType: "MANUAL", EntryStatus: status,
			AccountID: uuid.New(), AccountCode: "4000", AccountName: "x", AccountType: typ,
			DebitAmount: debit, CreditAmount: credit,
		}
	}
	rev, exp, asset := uuid.New(), uuid.New(), uuid.New()
	// versi 1: baris revenue masih DRAFT (9999) -- di versi 2 jadi POSTED (250,25).
	finV1 := []ch.FinanceJournalLineRow{fin("DRAFT", "REVENUE", rev, 0, 9999)}
	finV2 := []ch.FinanceJournalLineRow{
		fin("POSTED", "REVENUE", rev, 0, 250.25),
		fin("POSTED", "EXPENSE", exp, 80.10, 0),
		fin("POSTED", "ASSET", asset, 330.35, 0),
	}
	for _, batch := range []struct {
		rows []ch.FinanceJournalLineRow
		at   time.Time
	}{{finV1, v1}, {finV2, v2}} {
		if err := chClient.InsertFinanceJournalLines(ctx, batch.rows, batch.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, financeSourceTable, batch.rows, batch.at); err != nil {
			t.Fatal(err)
		}
	}

	sale := func(status string, id uuid.UUID, amount float64) ch.SalesOrderLineRow {
		return ch.SalesOrderLineRow{
			LineID: id, SalesOrderID: uuid.New(), CompanyID: companyID, SONumber: "SO-GOLD",
			OrderDate: date, OrderStatus: status, CustomerID: uuid.New(), CustomerCode: "C", CustomerName: "C",
			ProductName: "P", Quantity: 1, UnitPrice: amount, Amount: amount, UpdatedAt: v2,
		}
	}
	kept, flipped, draft := uuid.New(), uuid.New(), uuid.New()
	salesV1 := []ch.SalesOrderLineRow{sale("CONFIRMED", flipped, 1000)}
	salesV2 := []ch.SalesOrderLineRow{
		sale("CANCELLED", flipped, 1000), // dibatalkan sesudah dicatat
		sale("INVOICED", kept, 400.40),
		sale("DRAFT", draft, 7777),
	}
	for _, batch := range []struct {
		rows []ch.SalesOrderLineRow
		at   time.Time
	}{{salesV1, v1}, {salesV2, v2}} {
		if err := chClient.InsertSalesOrderLines(ctx, batch.rows, batch.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, salesSourceTable, batch.rows, batch.at); err != nil {
			t.Fatal(err)
		}
	}

	mv := func(typ string, id uuid.UUID, qty float64) ch.InventoryMovementRow {
		return ch.InventoryMovementRow{
			MovementID: id, CompanyID: companyID, WarehouseID: uuid.New(), WarehouseCode: "W", WarehouseName: "W",
			ProductID: uuid.New(), ProductSKU: "S", ProductName: "P", MovementType: typ,
			Quantity: qty, ReferenceType: "MANUAL", MovementDate: date,
		}
	}
	inA, outA, adj := uuid.New(), uuid.New(), uuid.New()
	// versi 1 mencatat kuantitas IN yang salah (500); versi 2 mengoreksinya.
	invV1 := []ch.InventoryMovementRow{mv("IN", inA, 500)}
	invV2 := []ch.InventoryMovementRow{mv("IN", inA, 120.5), mv("OUT", outA, 30.25), mv("ADJUST", adj, 9999)}
	for _, batch := range []struct {
		rows []ch.InventoryMovementRow
		at   time.Time
	}{{invV1, v1}, {invV2, v2}} {
		if err := chClient.InsertInventoryMovements(ctx, batch.rows, batch.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, inventorySourceTable, batch.rows, batch.at); err != nil {
			t.Fatal(err)
		}
	}

	res := lake.BuildAll(ctx, nil, true)
	for _, e := range res.Errors {
		t.Errorf("BuildAll: %s", e)
	}

	// --- finance ---
	wantFin, err := chClient.MonthlyFinanceSummary(ctx, companyID)
	if err != nil {
		t.Fatal(err)
	}
	gotFin := readGold[datalake.FinanceMonthlyRow](t, lake, datalake.GoldFinanceMonthly, companyID)
	if len(wantFin) != 1 || len(gotFin) != 1 {
		t.Fatalf("finance months: clickhouse=%d gold=%d, want 1 each", len(wantFin), len(gotFin))
	}
	if !gotFin[0].Revenue.Equal(wantFin[0].Revenue) || !gotFin[0].Expense.Equal(wantFin[0].Expense) {
		t.Errorf("finance gold revenue/expense = %s/%s, clickhouse = %s/%s",
			gotFin[0].Revenue, gotFin[0].Expense, wantFin[0].Revenue, wantFin[0].Expense)
	}
	if !gotFin[0].Revenue.Equal(decimal.RequireFromString("250.25")) || !gotFin[0].Expense.Equal(decimal.RequireFromString("80.10")) {
		t.Errorf("finance gold = %s/%s, want 250.25/80.10 (DRAFT 9999 must not count)", gotFin[0].Revenue, gotFin[0].Expense)
	}
	if gotFin[0].Month != wantFin[0].Month {
		t.Errorf("finance month gold=%s clickhouse=%s", gotFin[0].Month, wantFin[0].Month)
	}

	// --- sales ---
	wantSales, err := chClient.MonthlySalesSummary(ctx, companyID)
	if err != nil {
		t.Fatal(err)
	}
	gotSales := readGold[datalake.SalesMonthlyRow](t, lake, datalake.GoldSalesMonthly, companyID)
	if len(wantSales) != 1 || len(gotSales) != 1 {
		t.Fatalf("sales months: clickhouse=%d gold=%d, want 1 each", len(wantSales), len(gotSales))
	}
	if !gotSales[0].SalesValue.Equal(wantSales[0].SalesValue) {
		t.Errorf("sales gold = %s, clickhouse = %s", gotSales[0].SalesValue, wantSales[0].SalesValue)
	}
	if !gotSales[0].SalesValue.Equal(decimal.RequireFromString("400.40")) {
		t.Errorf("sales gold = %s, want 400.40 (CANCELLED and DRAFT must not count)", gotSales[0].SalesValue)
	}

	// --- inventory ---
	wantInv, err := chClient.MonthlyStockMovementSummary(ctx, companyID)
	if err != nil {
		t.Fatal(err)
	}
	gotInv := readGold[datalake.InventoryMonthlyRow](t, lake, datalake.GoldInventoryMonthly, companyID)
	if len(wantInv) != 1 || len(gotInv) != 1 {
		t.Fatalf("inventory months: clickhouse=%d gold=%d, want 1 each", len(wantInv), len(gotInv))
	}
	if !gotInv[0].StockIn.Equal(wantInv[0].StockIn) || !gotInv[0].StockOut.Equal(wantInv[0].StockOut) {
		t.Errorf("inventory gold in/out = %s/%s, clickhouse = %s/%s",
			gotInv[0].StockIn, gotInv[0].StockOut, wantInv[0].StockIn, wantInv[0].StockOut)
	}
	if !gotInv[0].StockIn.Equal(decimal.RequireFromString("120.5")) || !gotInv[0].StockOut.Equal(decimal.RequireFromString("30.25")) {
		t.Errorf("inventory gold = %s/%s, want 120.5/30.25 (corrected version wins, ADJUST must not count)", gotInv[0].StockIn, gotInv[0].StockOut)
	}
	if gotInv[0].Month != wantInv[0].Month {
		t.Errorf("inventory month gold=%s clickhouse=%s", gotInv[0].Month, wantInv[0].Month)
	}
}

func readGold[T any](t *testing.T, lake *datalake.Client, dataset string, companyID uuid.UUID) []T {
	t.Helper()
	lines, err := lake.ReadGold(context.Background(), dataset)
	if err != nil {
		t.Fatal(err)
	}
	var out []T
	for _, l := range lines {
		var probe struct {
			CompanyID string `json:"company_id"`
		}
		if err := json.Unmarshal(l, &probe); err != nil {
			t.Fatal(err)
		}
		if probe.CompanyID != companyID.String() {
			continue
		}
		var row T
		if err := json.Unmarshal(l, &row); err != nil {
			t.Fatal(err)
		}
		out = append(out, row)
	}
	return out
}

// TestGold_DowntimeAgreesWithClickHouse: Gold per (bulan, alasan) harus sama
// dengan Pareto ClickHouse untuk rentang bulan itu, termasuk catatan yang
// dikoreksi sesudah ditulis pertama kali.
func TestGold_DowntimeAgreesWithClickHouse(t *testing.T) {
	ctx := context.Background()
	lake := testLake(t)
	companyID, other := uuid.New(), uuid.New()
	v1, v2 := time.Now().Add(-time.Hour), time.Now()

	row := func(c uuid.UUID, id uuid.UUID, date, reason string, minutes int32) ch.ProductionDowntimeRow {
		r := downtimeRow(c, date, reason, minutes, t)
		r.DowntimeID = id
		return r
	}
	fixed := uuid.New()
	batches := []struct {
		rows []ch.ProductionDowntimeRow
		at   time.Time
	}{
		{[]ch.ProductionDowntimeRow{row(companyID, fixed, "2026-08-03", "BREAKDOWN", 500)}, v1},
		{[]ch.ProductionDowntimeRow{
			row(companyID, fixed, "2026-08-03", "BREAKDOWN", 40), // dikoreksi dari 500
			row(companyID, uuid.New(), "2026-08-20", "BREAKDOWN", 20),
			row(companyID, uuid.New(), "2026-08-04", "SETUP", 30),
			row(companyID, uuid.New(), "2026-09-02", "OTHER", 10),
			row(other, uuid.New(), "2026-08-03", "NO_OPERATOR", 999),
		}, v2},
	}
	for _, b := range batches {
		if err := chClient.InsertProductionDowntime(ctx, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, productionDowntimeSourceTable, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range lake.BuildAll(ctx, nil, true).Errors {
		t.Errorf("BuildAll: %s", e)
	}

	got := readGold[datalake.DowntimeMonthlyRow](t, lake, datalake.GoldDowntimeMonthly, companyID)
	if len(got) != 3 {
		t.Fatalf("downtime gold rows = %d, want 3 (Aug BREAKDOWN, Aug SETUP, Sep OTHER): %+v", len(got), got)
	}
	for _, m := range []struct{ from, to, month string }{
		{"2026-08-01", "2026-08-31", "2026-08-01"},
		{"2026-09-01", "2026-09-30", "2026-09-01"},
	} {
		from, to := mustDate(t, m.from), mustDate(t, m.to)
		want, err := chClient.ProductionDowntimePareto(ctx, companyID, &from, &to)
		if err != nil {
			t.Fatal(err)
		}
		gotBy := map[string]int64{}
		for _, g := range got {
			if g.Month == m.month {
				gotBy[g.ReasonCode] = g.Minutes
			}
		}
		if len(gotBy) != len(want) {
			t.Errorf("%s: gold %d alasan, clickhouse %d", m.month, len(gotBy), len(want))
		}
		for _, w := range want {
			if gotBy[w.ReasonCode] != w.Minutes {
				t.Errorf("%s %s: gold %d menit, clickhouse %d", m.month, w.ReasonCode, gotBy[w.ReasonCode], w.Minutes)
			}
		}
	}
	for _, g := range got {
		if g.Month == "2026-08-01" && g.ReasonCode == "BREAKDOWN" && g.Minutes != 60 {
			t.Errorf("Aug BREAKDOWN = %d, want 60 (40 dikoreksi + 20)", g.Minutes)
		}
	}
}

// TestGold_OEEAgreesWithClickHouse: tiga bulan yang masing-masing menguji satu
// cabang rumus (normal, Performance dipotong, tanpa unit => null), ditambah run
// OPEN yang tidak boleh ikut dan run yang dikoreksi sesudah ditulis pertama.
func TestGold_OEEAgreesWithClickHouse(t *testing.T) {
	ctx := context.Background()
	lake := testLake(t)
	companyID := uuid.New()
	v1, v2 := time.Now().Add(-time.Hour), time.Now()

	fixed := oeeRow(companyID, "2026-08-03", "CLOSED", 420, 60, 150, 10, 2.0, t)
	stale := fixed
	stale.PlannedMinutes, stale.QuantityGood = 9999, 1 // versi lama, harus tertimpa
	batches := []struct {
		rows []ch.ProductionOEERow
		at   time.Time
	}{
		{[]ch.ProductionOEERow{stale}, v1},
		{[]ch.ProductionOEERow{
			fixed,
			oeeRow(companyID, "2026-08-04", "OPEN", 480, 0, 0, 0, 2.0, t),
			oeeRow(companyID, "2026-09-02", "CLOSED", 100, 0, 100, 0, 2.0, t), // ideal 200 > run 100
			oeeRow(companyID, "2026-10-05", "CLOSED", 300, 30, 0, 0, 2.0, t),  // tanpa unit
			oeeRow(uuid.New(), "2026-08-03", "CLOSED", 111, 0, 5, 5, 1.0, t),  // company lain
		}, v2},
	}
	for _, b := range batches {
		if err := chClient.InsertProductionOEE(ctx, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, productionOEESourceTable, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range lake.BuildAll(ctx, nil, true).Errors {
		t.Errorf("BuildAll: %s", e)
	}

	want, err := chClient.ProductionOEEMonthlySummary(ctx, companyID)
	if err != nil {
		t.Fatal(err)
	}
	got := readGold[datalake.OEEMonthlyRow](t, lake, datalake.GoldOEEMonthly, companyID)
	if len(want) != 3 || len(got) != 3 {
		t.Fatalf("oee months: clickhouse=%d gold=%d, want 3 each", len(want), len(got))
	}
	same := func(label string, g, w *float64) {
		t.Helper()
		switch {
		case g == nil && w == nil:
		case g == nil || w == nil:
			t.Errorf("%s gold=%v clickhouse=%v (nil harus sama-sama nil)", label, g, w)
		case math.Abs(*g-*w) > 0.011:
			t.Errorf("%s gold=%.2f clickhouse=%.2f", label, *g, *w)
		}
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Month != w.Month || uint64(g.RunCount) != w.RunCount ||
			g.PlannedMinutes != w.PlannedMinutes || g.DowntimeMinutes != w.DowntimeMinutes || g.RunTimeMinutes != w.RunTimeMinutes {
			t.Errorf("%s: gold %+v != clickhouse %+v", w.Month, g, w)
		}
		same(w.Month+" availability", g.AvailabilityPct, w.AvailabilityPct)
		same(w.Month+" performance", g.PerformancePct, w.PerformancePct)
		same(w.Month+" quality", g.QualityPct, w.QualityPct)
		same(w.Month+" oee", g.OEEPct, w.OEEPct)
		if g.PerformanceCapped != w.PerformanceCapped {
			t.Errorf("%s capped gold=%v clickhouse=%v", w.Month, g.PerformanceCapped, w.PerformanceCapped)
		}
	}
	if got[0].OEEPct == nil || *got[0].OEEPct != 71.43 {
		t.Errorf("Aug OEE = %v, want 71.43", got[0].OEEPct)
	}
	if !got[1].PerformanceCapped || got[2].OEEPct != nil {
		t.Errorf("Sep capped=%v (want true), Oct OEE=%v (want nil)", got[1].PerformanceCapped, got[2].OEEPct)
	}
}

// TestGold_QCAgreesWithClickHouse: cacah per hasil, kuantitas, dan defect rate
// (null untuk bulan tanpa unit) harus sama dengan QCMonthlySummary, termasuk
// inspeksi yang dikoreksi sesudah ditulis pertama kali.
func TestGold_QCAgreesWithClickHouse(t *testing.T) {
	ctx := context.Background()
	lake := testLake(t)
	companyID := uuid.New()
	v1, v2 := time.Now().Add(-time.Hour), time.Now()

	fixed := qcRow(companyID, "2026-08-03", "PASS", 100, 0, t)
	stale := fixed
	stale.Result, stale.FailedQuantity = "FAIL", 100 // versi lama, harus tertimpa
	batches := []struct {
		rows []ch.QCInspectionRow
		at   time.Time
	}{
		{[]ch.QCInspectionRow{stale}, v1},
		{[]ch.QCInspectionRow{
			fixed,
			qcRow(companyID, "2026-08-10", "PARTIAL", 1000, 37.5, t),
			qcRow(companyID, "2026-08-11", "FAIL", 2, 2, t),
			qcRow(companyID, "2026-09-02", "PASS", 0, 0, t), // tanpa unit
			qcRow(uuid.New(), "2026-08-03", "FAIL", 500, 500, t),
		}, v2},
	}
	for _, b := range batches {
		if err := chClient.InsertQCInspections(ctx, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, qcSourceTable, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range lake.BuildAll(ctx, nil, true).Errors {
		t.Errorf("BuildAll: %s", e)
	}

	want, err := chClient.QCMonthlySummary(ctx, companyID)
	if err != nil {
		t.Fatal(err)
	}
	got := readGold[datalake.QCMonthlyRow](t, lake, datalake.GoldQCMonthly, companyID)
	if len(want) != 2 || len(got) != 2 {
		t.Fatalf("qc months: clickhouse=%d gold=%d, want 2 each", len(want), len(got))
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Month != w.Month || uint64(g.InspectionCount) != w.InspectionsQty ||
			uint64(g.PassCount) != w.PassCount || uint64(g.FailCount) != w.FailCount || uint64(g.PartialCount) != w.PartialCount {
			t.Errorf("%s counts: gold %+v != clickhouse %+v", w.Month, g, w)
		}
		if !g.InspectedQuantity.Equal(w.InspectedQty) || !g.FailedQuantity.Equal(w.FailedQty) {
			t.Errorf("%s qty: gold %s/%s, clickhouse %s/%s", w.Month, g.InspectedQuantity, g.FailedQuantity, w.InspectedQty, w.FailedQty)
		}
		switch {
		case g.DefectRatePct == nil && w.DefectRatePct == nil:
		case g.DefectRatePct == nil || w.DefectRatePct == nil:
			t.Errorf("%s defect rate gold=%v clickhouse=%v (nil harus sama-sama nil)", w.Month, g.DefectRatePct, w.DefectRatePct)
		case math.Abs(*g.DefectRatePct-*w.DefectRatePct) > 0.0001:
			t.Errorf("%s defect rate gold=%v clickhouse=%v", w.Month, *g.DefectRatePct, *w.DefectRatePct)
		}
	}
	// Agustus: 100 (PASS, dikoreksi) + 1000 + 2 unit; gagal 0 + 37.5 + 2.
	if got[0].PassCount != 1 || got[0].PartialCount != 1 || got[0].FailCount != 1 {
		t.Errorf("Aug counts = %d/%d/%d, want 1/1/1 (versi lama FAIL harus tertimpa)", got[0].PassCount, got[0].PartialCount, got[0].FailCount)
	}
	if got[1].DefectRatePct != nil {
		t.Errorf("Sep defect rate = %v, want nil (tanpa unit)", *got[1].DefectRatePct)
	}
}

// TestGold_ProductionAgreesWithClickHouse: realisasi hanya dari WO COMPLETED,
// rencana dari semua WO bulan itu, dan WO yang statusnya berubah sesudah
// ditulis pertama kali memakai versi terbaru.
func TestGold_ProductionAgreesWithClickHouse(t *testing.T) {
	ctx := context.Background()
	lake := testLake(t)
	companyID := uuid.New()
	v1, v2 := time.Now().Add(-time.Hour), time.Now()
	f := func(v float64) *float64 { return &v }

	moved := productionRow(companyID, "2026-08-03", "IN_PROGRESS", 100, f(10), t)
	done := moved
	done.Status, done.QuantityProduced = "COMPLETED", f(80) // selesai sesudah versi 1
	batches := []struct {
		rows []ch.ProductionWorkOrderRow
		at   time.Time
	}{
		{[]ch.ProductionWorkOrderRow{moved}, v1},
		{[]ch.ProductionWorkOrderRow{
			done,
			productionRow(companyID, "2026-08-10", "IN_PROGRESS", 50, f(30), t), // belum final: tidak masuk realisasi
			productionRow(companyID, "2026-08-11", "DRAFT", 20, nil, t),
			productionRow(companyID, "2026-09-02", "COMPLETED", 0, f(0), t), // rencana nol
			productionRow(uuid.New(), "2026-08-03", "COMPLETED", 999, f(999), t),
		}, v2},
	}
	for _, b := range batches {
		if err := chClient.InsertProductionWorkOrders(ctx, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, productionSourceTable, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range lake.BuildAll(ctx, nil, true).Errors {
		t.Errorf("BuildAll: %s", e)
	}

	want, err := chClient.ProductionMonthlySummary(ctx, companyID)
	if err != nil {
		t.Fatal(err)
	}
	got := readGold[datalake.ProductionMonthlyRow](t, lake, datalake.GoldProductionMonthly, companyID)
	if len(want) != 2 || len(got) != 2 {
		t.Fatalf("production months: clickhouse=%d gold=%d, want 2 each", len(want), len(got))
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Month != w.Month || uint64(g.WorkOrderCount) != w.WorkOrderCount || uint64(g.CompletedCount) != w.CompletedCount ||
			!g.QuantityPlanned.Equal(w.QuantityPlanned) || !g.QuantityDone.Equal(w.QuantityDone) {
			t.Errorf("%s: gold %+v != clickhouse %+v", w.Month, g, w)
		}
		switch {
		case g.AchievementPct == nil && w.AchievementPct == nil:
		case g.AchievementPct == nil || w.AchievementPct == nil:
			t.Errorf("%s achievement gold=%v clickhouse=%v (nil harus sama-sama nil)", w.Month, g.AchievementPct, w.AchievementPct)
		case math.Abs(*g.AchievementPct-*w.AchievementPct) > 0.0001:
			t.Errorf("%s achievement gold=%v clickhouse=%v", w.Month, *g.AchievementPct, *w.AchievementPct)
		}
	}
	// Agustus: rencana 100+50+20, realisasi 80 (hanya WO yang selesai).
	if !got[0].QuantityPlanned.Equal(decimal.NewFromInt(170)) || !got[0].QuantityDone.Equal(decimal.NewFromInt(80)) {
		t.Errorf("Aug planned/done = %s/%s, want 170/80", got[0].QuantityPlanned, got[0].QuantityDone)
	}
	if got[1].AchievementPct != nil {
		t.Errorf("Sep achievement = %v, want nil (rencana nol)", *got[1].AchievementPct)
	}
}

// TestGold_EcommerceAgreesWithClickHouse: order unik (satu order, banyak baris),
// CANCELLED dibuang, dan baris yang dibatalkan sesudah ditulis pertama kali.
func TestGold_EcommerceAgreesWithClickHouse(t *testing.T) {
	ctx := context.Background()
	lake := testLake(t)
	companyID := uuid.New()
	v1, v2 := time.Now().Add(-time.Hour), time.Now()
	orderA, orderB, orderC := uuid.New(), uuid.New(), uuid.New()

	flipped := ecomRow(companyID, orderC, "PENDING", 1, 5000, "2026-08-04", t)
	cancelled := flipped
	cancelled.OrderStatus = "CANCELLED" // dibatalkan sesudah versi 1
	batches := []struct {
		rows []ch.EcommerceOrderLineRow
		at   time.Time
	}{
		{[]ch.EcommerceOrderLineRow{flipped}, v1},
		{[]ch.EcommerceOrderLineRow{
			cancelled,
			ecomRow(companyID, orderA, "PAID", 2, 100, "2026-08-03", t),
			ecomRow(companyID, orderA, "PAID", 1, 50.5, "2026-08-03", t), // order yang sama, baris kedua
			ecomRow(companyID, orderB, "PENDING", 3, 300, "2026-09-01", t),
			ecomRow(uuid.New(), uuid.New(), "PAID", 1, 999, "2026-08-03", t),
		}, v2},
	}
	for _, b := range batches {
		if err := chClient.InsertEcommerceOrderLines(ctx, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, ecommerceSourceTable, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range lake.BuildAll(ctx, nil, true).Errors {
		t.Errorf("BuildAll: %s", e)
	}

	want, err := chClient.EcommerceMonthlySummary(ctx, companyID)
	if err != nil {
		t.Fatal(err)
	}
	got := readGold[datalake.EcommerceMonthlyRow](t, lake, datalake.GoldEcommerceMonthly, companyID)
	if len(want) != 2 || len(got) != 2 {
		t.Fatalf("ecommerce months: clickhouse=%d gold=%d, want 2 each", len(want), len(got))
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Month != w.Month || uint64(g.OrderCount) != w.OrderCount || uint64(g.LineCount) != w.LineCount ||
			!g.ItemsSold.Equal(w.ItemsSold) || !g.Revenue.Equal(w.Revenue) {
			t.Errorf("%s: gold %+v != clickhouse %+v", w.Month, g, w)
		}
		if g.AvgOrderValue == nil || w.AvgOrderSize == nil || math.Abs(*g.AvgOrderValue-*w.AvgOrderSize) > 0.0001 {
			t.Errorf("%s avg order value gold=%v clickhouse=%v", w.Month, g.AvgOrderValue, w.AvgOrderSize)
		}
	}
	// Agustus: satu order (A) dengan dua baris; order C yang dibatalkan tidak ikut.
	if got[0].OrderCount != 1 || got[0].LineCount != 2 || !got[0].Revenue.Equal(decimal.RequireFromString("150.5")) {
		t.Errorf("Aug = %d order / %d baris / %s, want 1 / 2 / 150.5", got[0].OrderCount, got[0].LineCount, got[0].Revenue)
	}
}

// TestGold_TicketingAgreesWithClickHouse menjaga dua jebakan yang tidak terlihat
// di data berzona UTC: (1) bulan ditentukan dari instan UTC, bukan dari awalan
// teks yang ditulis Bronze dengan offset zona asal; (2) lama penyelesaian
// adalah selisih BATAS menit, jadi 10:00:59 -> 10:01:01 bernilai 1 menit.
func TestGold_TicketingAgreesWithClickHouse(t *testing.T) {
	ctx := context.Background()
	lake := testLake(t)
	companyID := uuid.New()
	v1, v2 := time.Now().Add(-time.Hour), time.Now()
	wib := time.FixedZone("WIB", 7*3600)
	west := time.FixedZone("UTC-5", -5*3600)

	mk := func(created time.Time, priority string, resolved *time.Time) ch.TicketingTicketRow {
		r := ticketRow(companyID, "2026-08-01T00:00:00Z", priority, 0)
		r.CreatedAt, r.ResolvedAt, r.UpdatedAt = created, resolved, created
		return r
	}
	at := func(tm time.Time) *time.Time { return &tm }

	// 01/09 03:00 WIB = 31/08 20:00 UTC -> Agustus (teks "2026-09" salah).
	aug := mk(time.Date(2026, 9, 1, 3, 0, 0, 0, wib), "NORMAL", nil)
	// 31/08 23:30 UTC-5 = 01/09 04:30 UTC -> September (teks "2026-08" salah).
	sep := mk(time.Date(2026, 8, 31, 23, 30, 0, 0, west), "URGENT", nil)
	// 10:00:59 -> 10:01:01 : dua detik, tapi melewati satu batas menit.
	c1 := time.Date(2026, 8, 10, 10, 0, 59, 0, time.UTC)
	boundary := mk(c1, "NORMAL", at(time.Date(2026, 8, 10, 10, 1, 1, 0, time.UTC)))
	// selesai tepat 90 menit.
	c2 := time.Date(2026, 8, 12, 8, 0, 0, 0, time.UTC)
	ninety := mk(c2, "URGENT", at(c2.Add(90*time.Minute)))
	// versi lama: belum selesai; versi baru (id sama): sudah selesai.
	c3 := time.Date(2026, 8, 15, 9, 0, 0, 0, time.UTC)
	later := mk(c3, "NORMAL", nil)
	laterDone := later
	laterDone.ResolvedAt = at(c3.Add(30 * time.Minute))
	other := mk(time.Date(2026, 8, 5, 9, 0, 0, 0, time.UTC), "URGENT", nil)
	other.CompanyID = uuid.New()

	batches := []struct {
		rows []ch.TicketingTicketRow
		at   time.Time
	}{
		{[]ch.TicketingTicketRow{later}, v1},
		{[]ch.TicketingTicketRow{aug, sep, boundary, ninety, laterDone, other}, v2},
	}
	for _, b := range batches {
		if err := chClient.InsertTicketingTickets(ctx, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, ticketingSourceTable, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range lake.BuildAll(ctx, nil, true).Errors {
		t.Errorf("BuildAll: %s", e)
	}

	want, err := chClient.TicketingMonthlySummary(ctx, companyID)
	if err != nil {
		t.Fatal(err)
	}
	got := readGold[datalake.TicketingMonthlyRow](t, lake, datalake.GoldTicketingMonthly, companyID)
	if len(want) != 2 || len(got) != 2 {
		t.Fatalf("ticketing months: clickhouse=%d gold=%d, want 2 each: %+v", len(want), len(got), got)
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Month != w.Month || uint64(g.TicketCount) != w.TicketCount || uint64(g.ResolvedCount) != w.ResolvedCount ||
			uint64(g.OpenCount) != w.OpenCount || uint64(g.UrgentCount) != w.UrgentCount {
			t.Errorf("%s: gold %+v != clickhouse %+v", w.Month, g, w)
		}
		switch {
		case g.AvgResolveHours == nil && w.AvgResolveHours == nil:
		case g.AvgResolveHours == nil || w.AvgResolveHours == nil:
			t.Errorf("%s avg hours gold=%v clickhouse=%v (nil harus sama-sama nil)", w.Month, g.AvgResolveHours, w.AvgResolveHours)
		case math.Abs(*g.AvgResolveHours-*w.AvgResolveHours) > 0.0001:
			t.Errorf("%s avg hours gold=%v clickhouse=%v", w.Month, *g.AvgResolveHours, *w.AvgResolveHours)
		}
	}
	// Agustus: aug(open) + boundary(1m) + ninety(90m) + later(30m) = 4 tiket, 3 selesai.
	if got[0].TicketCount != 4 || got[0].ResolvedCount != 3 || got[0].ResolveMinutes != 121 {
		t.Errorf("Aug = %d tiket / %d selesai / %d menit, want 4 / 3 / 121", got[0].TicketCount, got[0].ResolvedCount, got[0].ResolveMinutes)
	}
	if got[1].TicketCount != 1 || got[1].UrgentCount != 1 || got[1].AvgResolveHours != nil {
		t.Errorf("Sep = %+v, want 1 tiket URGENT tanpa rata-rata", got[1])
	}
}

// TestGold_FleetAgreesWithClickHouse: lama pengiriman = selisih batas menit,
// hanya untuk DELIVERED yang punya kedua timestamp; CANCELLED dan DELIVERED
// tanpa timestamp tetap dihitung di total tetapi tidak ikut rata-rata; dan
// timestamp berzona lain menunjuk instan yang sama.
func TestGold_FleetAgreesWithClickHouse(t *testing.T) {
	ctx := context.Background()
	lake := testLake(t)
	companyID := uuid.New()
	v1, v2 := time.Now().Add(-time.Hour), time.Now()
	wib := time.FixedZone("WIB", 7*3600)
	day := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 0, 0, 0, 0, time.UTC) }
	at := func(tm time.Time) *time.Time { return &tm }

	// 10:00:59 -> 10:01:01 : dua detik, satu batas menit.
	boundary := fleetDelivery(companyID, day(8, 3), "DELIVERED",
		at(time.Date(2026, 8, 3, 10, 0, 59, 0, time.UTC)), at(time.Date(2026, 8, 3, 10, 1, 1, 0, time.UTC)))
	// 08:00 UTC dikirim, tiba 17:30 WIB (= 10:30 UTC): 150 menit.
	zoned := fleetDelivery(companyID, day(8, 4), "DELIVERED",
		at(time.Date(2026, 8, 4, 8, 0, 0, 0, time.UTC)), at(time.Date(2026, 8, 4, 17, 30, 0, 0, wib)))
	cancelled := fleetDelivery(companyID, day(8, 5), "CANCELLED", nil, nil)
	noStamp := fleetDelivery(companyID, day(8, 6), "DELIVERED", nil, nil)
	// versi lama: masih dalam perjalanan; versi baru (id sama): sudah tiba, 45 menit.
	disp := time.Date(2026, 9, 2, 9, 0, 0, 0, time.UTC)
	moving := fleetDelivery(companyID, day(9, 2), "IN_TRANSIT", at(disp), nil)
	arrived := moving
	arrived.Status, arrived.DeliveredAt = "DELIVERED", at(disp.Add(45*time.Minute))
	open := fleetDelivery(companyID, day(10, 1), "PENDING", nil, nil)
	other := fleetDelivery(uuid.New(), day(8, 3), "DELIVERED", at(disp), at(disp.Add(time.Hour)))

	batches := []struct {
		rows []ch.FleetDeliveryOrderRow
		at   time.Time
	}{
		{[]ch.FleetDeliveryOrderRow{moving}, v1},
		{[]ch.FleetDeliveryOrderRow{boundary, zoned, cancelled, noStamp, arrived, open, other}, v2},
	}
	for _, b := range batches {
		if err := chClient.InsertFleetDeliveryOrders(ctx, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, fleetSourceTable, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range lake.BuildAll(ctx, nil, true).Errors {
		t.Errorf("BuildAll: %s", e)
	}

	want, err := chClient.FleetDeliveryMonthlySummary(ctx, companyID)
	if err != nil {
		t.Fatal(err)
	}
	got := readGold[datalake.FleetMonthlyRow](t, lake, datalake.GoldFleetMonthly, companyID)
	if len(want) != 3 || len(got) != 3 {
		t.Fatalf("fleet months: clickhouse=%d gold=%d, want 3 each: %+v", len(want), len(got), got)
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Month != w.Month || uint64(g.TotalDeliveries) != w.TotalDeliveries ||
			uint64(g.DeliveredCount) != w.DeliveredCount || uint64(g.CancelledCount) != w.CancelledCount {
			t.Errorf("%s: gold %+v != clickhouse %+v", w.Month, g, w)
		}
		switch {
		case g.AvgDeliveryHours == nil && w.AvgDeliveryHours == nil:
		case g.AvgDeliveryHours == nil || w.AvgDeliveryHours == nil:
			t.Errorf("%s avg hours gold=%v clickhouse=%v (nil harus sama-sama nil)", w.Month, g.AvgDeliveryHours, w.AvgDeliveryHours)
		case math.Abs(*g.AvgDeliveryHours-*w.AvgDeliveryHours) > 0.0001:
			t.Errorf("%s avg hours gold=%v clickhouse=%v", w.Month, *g.AvgDeliveryHours, *w.AvgDeliveryHours)
		}
	}
	// Agustus: 4 surat jalan (boundary 1m + zoned 150m + cancelled + tanpa timestamp), 3 DELIVERED.
	if got[0].TotalDeliveries != 4 || got[0].DeliveredCount != 3 || got[0].DurationSamples != 2 || got[0].DurationMinutes != 151 {
		t.Errorf("Aug = %+v, want 4 total / 3 delivered / 2 sampel / 151 menit", got[0])
	}
	if got[2].AvgDeliveryHours != nil {
		t.Errorf("Oct avg = %v, want nil (belum ada pengiriman selesai)", *got[2].AvgDeliveryHours)
	}
}

// TestGold_HRLeaveAgreesWithClickHouse: pengajuan dihitung dari semua status,
// hari hanya dari APPROVED, jenis di luar ANNUAL/SICK/UNPAID masuk "other", dan
// pengajuan yang berubah status sesudah ditulis pertama kali memakai versi baru.
func TestGold_HRLeaveAgreesWithClickHouse(t *testing.T) {
	ctx := context.Background()
	lake := testLake(t)
	companyID := uuid.New()
	v1, v2 := time.Now().Add(-time.Hour), time.Now()

	pending := hrLeave(companyID, "ANNUAL", "PENDING", 5, "2026-08-03")
	approved := pending
	approved.Status = "APPROVED" // disetujui sesudah versi 1
	batches := []struct {
		rows []ch.HRLeaveRow
		at   time.Time
	}{
		{[]ch.HRLeaveRow{pending}, v1},
		{[]ch.HRLeaveRow{
			approved,
			hrLeave(companyID, "SICK", "APPROVED", 2, "2026-08-10"),
			hrLeave(companyID, "UNPAID", "APPROVED", 1, "2026-08-11"),
			hrLeave(companyID, "MATERNITY", "APPROVED", 90, "2026-08-12"),
			hrLeave(companyID, "ANNUAL", "REJECTED", 7, "2026-08-13"), // ditolak: hanya dihitung sebagai pengajuan
			hrLeave(companyID, "SICK", "CANCELLED", 3, "2026-09-01"),  // bulan tanpa hari disetujui
			hrLeave(uuid.New(), "ANNUAL", "APPROVED", 9, "2026-08-03"),
		}, v2},
	}
	for _, b := range batches {
		if err := chClient.InsertHRLeaveRequests(ctx, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, hrLeaveSourceTable, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range lake.BuildAll(ctx, nil, true).Errors {
		t.Errorf("BuildAll: %s", e)
	}

	want, err := chClient.HRLeaveMonthlySummary(ctx, companyID)
	if err != nil {
		t.Fatal(err)
	}
	got := readGold[datalake.HRLeaveMonthlyRow](t, lake, datalake.GoldHRLeaveMonthly, companyID)
	if len(want) != 2 || len(got) != 2 {
		t.Fatalf("leave months: clickhouse=%d gold=%d, want 2 each: %+v", len(want), len(got), got)
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Month != w.Month || uint64(g.TotalRequests) != w.TotalRequests || uint64(g.ApprovedCount) != w.ApprovedCount ||
			g.AnnualDays != w.AnnualDays || g.SickDays != w.SickDays || g.UnpaidDays != w.UnpaidDays || g.OtherDays != w.OtherDays {
			t.Errorf("%s: gold %+v != clickhouse %+v", w.Month, g, w)
		}
	}
	// Agustus: 5 pengajuan, 4 disetujui; hari 5/2/1/90 (REJECTED 7 tidak ikut).
	if got[0].TotalRequests != 5 || got[0].ApprovedCount != 4 || got[0].AnnualDays != 5 || got[0].OtherDays != 90 {
		t.Errorf("Aug = %+v, want 5 pengajuan / 4 disetujui / annual 5 / other 90", got[0])
	}
	if got[1].ApprovedCount != 0 || got[1].SickDays != 0 {
		t.Errorf("Sep = %+v, want tanpa hari disetujui", got[1])
	}
}

// TestGold_PayrollAgreesWithClickHouse: hanya run POSTED, kehadiran dari total
// hari (bukan rata-rata persen per orang), dan baris yang run-nya baru di-POST
// sesudah ditulis pertama kali memakai versi baru.
func TestGold_PayrollAgreesWithClickHouse(t *testing.T) {
	ctx := context.Background()
	lake := testLake(t)
	companyID := uuid.New()
	v1, v2 := time.Now().Add(-time.Hour), time.Now()

	draft := payrollRow(companyID, "2026-08", "DRAFT", 1000, 100, 900, 20, 20)
	posted := draft
	posted.RunStatus = "POSTED" // di-POST sesudah versi 1
	batches := []struct {
		rows []ch.HRPayrollDetailRow
		at   time.Time
	}{
		{[]ch.HRPayrollDetailRow{draft}, v1},
		{[]ch.HRPayrollDetailRow{
			posted,
			// karyawan paruh bulan: kehadiran total 20+5 / 20+5 vs rata-rata persen 100%.
			payrollRow(companyID, "2026-08", "POSTED", 500.5, 50.25, 450.25, 5, 5),
			payrollRow(companyID, "2026-08", "POSTED", 2000, 200, 1800, 20, 10),
			payrollRow(companyID, "2026-08", "DRAFT", 9999, 0, 9999, 20, 20), // tidak ikut
			payrollRow(companyID, "2026-09", "POSTED", 100, 10, 90, 0, 0),    // tanpa hari kerja
			payrollRow(uuid.New(), "2026-08", "POSTED", 777, 7, 770, 20, 20),
		}, v2},
	}
	for _, b := range batches {
		if err := chClient.InsertHRPayrollDetails(ctx, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, hrSourceTable, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range lake.BuildAll(ctx, nil, true).Errors {
		t.Errorf("BuildAll: %s", e)
	}

	want, err := chClient.PayrollPeriodSummary(ctx, companyID)
	if err != nil {
		t.Fatal(err)
	}
	got := readGold[datalake.PayrollPeriodRow](t, lake, datalake.GoldPayrollPeriod, companyID)
	if len(want) != 2 || len(got) != 2 {
		t.Fatalf("payroll periods: clickhouse=%d gold=%d, want 2 each: %+v", len(want), len(got), got)
	}
	near := func(label string, g, w *float64) {
		t.Helper()
		switch {
		case g == nil && w == nil:
		case g == nil || w == nil:
			t.Errorf("%s gold=%v clickhouse=%v (nil harus sama-sama nil)", label, g, w)
		case math.Abs(*g-*w) > 0.0001:
			t.Errorf("%s gold=%v clickhouse=%v", label, *g, *w)
		}
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Period != w.Period || uint64(g.EmployeeCount) != w.EmployeeCount ||
			!g.TotalGross.Equal(w.TotalGross) || !g.TotalDeduction.Equal(w.TotalDeducted) || !g.TotalNet.Equal(w.TotalNet) {
			t.Errorf("%s: gold %+v != clickhouse %+v", w.Period, g, w)
		}
		near(w.Period+" avg net", g.AvgNet, w.AvgNet)
		near(w.Period+" attendance", g.AttendancePct, w.AttendancePct)
	}
	// Agustus: 3 karyawan POSTED (draft 9999 tidak ikut); hadir 20+5+10 dari 20+5+20 hari.
	if got[0].EmployeeCount != 3 || !got[0].TotalNet.Equal(decimal.RequireFromString("3150.25")) ||
		got[0].PresentDays != 35 || got[0].WorkingDays != 45 {
		t.Errorf("Aug = %+v, want 3 karyawan / net 3150.25 / hadir 35 dari 45", got[0])
	}
	if got[1].AttendancePct != nil {
		t.Errorf("Sep attendance = %v, want nil (tanpa hari kerja)", *got[1].AttendancePct)
	}
}

// TestGold_PurchasingSupplierAgreesWithClickHouse: hanya PO RECEIVED/INVOICED,
// PO unik (satu PO, banyak baris), dan PO yang berubah status sesudah ditulis.
func TestGold_PurchasingSupplierAgreesWithClickHouse(t *testing.T) {
	ctx := context.Background()
	lake := testLake(t)
	companyID := uuid.New()
	v1, v2 := time.Now().Add(-time.Hour), time.Now()
	poA, poB := uuid.New(), uuid.New()

	pending := purchasingRow(companyID, poB, "SUP-B", "CONFIRMED", 900, t)
	received := pending
	received.OrderStatus = "RECEIVED" // diterima sesudah versi 1
	batches := []struct {
		rows []ch.PurchasingOrderLineRow
		at   time.Time
	}{
		{[]ch.PurchasingOrderLineRow{pending}, v1},
		{[]ch.PurchasingOrderLineRow{
			received,
			purchasingRow(companyID, poA, "SUP-A", "RECEIVED", 1000, t),
			purchasingRow(companyID, poA, "SUP-A", "RECEIVED", 500, t), // PO yang sama
			purchasingRow(companyID, uuid.New(), "SUP-A", "INVOICED", 250, t),
			purchasingRow(companyID, uuid.New(), "SUP-A", "DRAFT", 9999, t),
			purchasingRow(uuid.New(), uuid.New(), "SUP-A", "RECEIVED", 777, t),
		}, v2},
	}
	for _, b := range batches {
		if err := chClient.InsertPurchasingOrderLines(ctx, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, purchasingSourceTable, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range lake.BuildAll(ctx, nil, true).Errors {
		t.Errorf("BuildAll: %s", e)
	}

	want, err := chClient.PurchasingSupplierSummary(ctx, companyID)
	if err != nil {
		t.Fatal(err)
	}
	got := readGold[datalake.PurchasingSupplierRow](t, lake, datalake.GoldPurchasingSupplier, companyID)
	if len(want) != 2 || len(got) != 2 {
		t.Fatalf("suppliers: clickhouse=%d gold=%d, want 2 each", len(want), len(got))
	}
	byCode := map[string]datalake.PurchasingSupplierRow{}
	for _, g := range got {
		byCode[g.SupplierCode] = g
	}
	for _, w := range want {
		g, ok := byCode[w.SupplierCode]
		if !ok || uint64(g.OrderCount) != w.OrderCount || uint64(g.LineCount) != w.LineCount || !g.TotalSpend.Equal(w.TotalSpend) {
			t.Errorf("%s: gold %+v != clickhouse %+v", w.SupplierCode, g, w)
		}
	}
	// SUP-A: dua PO (A dengan 2 baris + satu INVOICED), 1750; DRAFT tidak ikut.
	if a := byCode["SUP-A"]; a.OrderCount != 2 || a.LineCount != 3 || !a.TotalSpend.Equal(decimal.NewFromInt(1750)) {
		t.Errorf("SUP-A = %d order / %d baris / %s, want 2 / 3 / 1750", a.OrderCount, a.LineCount, a.TotalSpend)
	}
}

// TestGold_CRMPipelineAgreesWithClickHouse: semua stage (termasuk WON/LOST),
// weighted amount, dan deal yang pindah stage sesudah ditulis pertama kali.
func TestGold_CRMPipelineAgreesWithClickHouse(t *testing.T) {
	ctx := context.Background()
	lake := testLake(t)
	companyID := uuid.New()
	v1, v2 := time.Now().Add(-time.Hour), time.Now()
	now := time.Now()
	opp := func(cid uuid.UUID, id uuid.UUID, stage string, amount float64, prob int32) ch.CRMOpportunityRow {
		return ch.CRMOpportunityRow{
			OpportunityID: id, CompanyID: cid, OpportunityNumber: "OPP-" + id.String()[:4],
			AccountID: uuid.New(), AccountName: "Acc", OpportunityName: "Deal",
			Stage: stage, Amount: amount, Probability: prob, CreatedAt: now, UpdatedAt: now,
		}
	}
	moving := uuid.New()
	early := opp(companyID, moving, "PROPOSAL", 1000, 50)
	won := early
	won.Stage, won.Probability = "WON", 100 // menang sesudah versi 1
	batches := []struct {
		rows []ch.CRMOpportunityRow
		at   time.Time
	}{
		{[]ch.CRMOpportunityRow{early}, v1},
		{[]ch.CRMOpportunityRow{
			won,
			opp(companyID, uuid.New(), "PROSPECTING", 100, 10),
			opp(companyID, uuid.New(), "PROSPECTING", 200, 10),
			opp(companyID, uuid.New(), "LOST", 400, 0),
			opp(uuid.New(), uuid.New(), "WON", 999, 100),
		}, v2},
	}
	for _, b := range batches {
		if err := chClient.InsertCRMOpportunities(ctx, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, crmSourceTable, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range lake.BuildAll(ctx, nil, true).Errors {
		t.Errorf("BuildAll: %s", e)
	}

	want, err := chClient.CRMPipelineSummary(ctx, companyID)
	if err != nil {
		t.Fatal(err)
	}
	got := readGold[datalake.CRMPipelineRow](t, lake, datalake.GoldCRMPipeline, companyID)
	if len(want) != 3 || len(got) != 3 {
		t.Fatalf("stages: clickhouse=%d gold=%d, want 3 each", len(want), len(got))
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Stage != w.Stage || uint64(g.OpportunityCount) != w.OpportunityCount ||
			!g.TotalAmount.Equal(w.TotalAmount) || !g.WeightedAmount.Equal(w.WeightedAmount) {
			t.Errorf("%s: gold %+v != clickhouse %+v", w.Stage, g, w)
		}
	}
	// PROSPECTING: 2 deal, 300, weighted 30; deal yang menang tidak tersisa di PROPOSAL.
	if got[0].Stage != "PROSPECTING" || got[0].OpportunityCount != 2 || !got[0].WeightedAmount.Equal(decimal.NewFromInt(30)) {
		t.Errorf("PROSPECTING = %+v, want 2 deal / weighted 30", got[0])
	}
}

// TestGold_ProjectCostAgreesWithClickHouse: hanya timesheet POSTED, dan
// timesheet yang berubah status sesudah ditulis pertama kali.
func TestGold_ProjectCostAgreesWithClickHouse(t *testing.T) {
	ctx := context.Background()
	lake := testLake(t)
	companyID := uuid.New()
	v1, v2 := time.Now().Add(-time.Hour), time.Now()
	now := time.Now()
	ts := func(cid uuid.UUID, code, status string, hours, amount float64) ch.ProjectTimesheetRow {
		return ch.ProjectTimesheetRow{
			TimesheetID: uuid.New(), CompanyID: cid, ProjectID: uuid.New(), ProjectCode: code,
			ProjectName: "Proyek " + code, ProjectStatus: "ACTIVE", EmployeeID: uuid.New(), EmployeeName: "Budi",
			WorkDate: now, Hours: hours, HourlyRate: amount / hours, Amount: amount, Status: status,
			CreatedAt: now, UpdatedAt: now,
		}
	}
	approved := ts(companyID, "PRJ-B", "APPROVED", 4, 400)
	posted := approved
	posted.Status = "POSTED" // diposting ke GL sesudah versi 1
	batches := []struct {
		rows []ch.ProjectTimesheetRow
		at   time.Time
	}{
		{[]ch.ProjectTimesheetRow{approved}, v1},
		{[]ch.ProjectTimesheetRow{
			posted,
			ts(companyID, "PRJ-A", "POSTED", 8, 800),
			ts(companyID, "PRJ-A", "POSTED", 2, 200),
			ts(companyID, "PRJ-A", "DRAFT", 5, 5000),
			ts(companyID, "PRJ-A", "REJECTED", 1, 9999),
			ts(uuid.New(), "PRJ-A", "POSTED", 1, 777),
		}, v2},
	}
	for _, b := range batches {
		if err := chClient.InsertProjectTimesheets(ctx, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, projectSourceTable, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range lake.BuildAll(ctx, nil, true).Errors {
		t.Errorf("BuildAll: %s", e)
	}

	want, err := chClient.ProjectCostSummary(ctx, companyID)
	if err != nil {
		t.Fatal(err)
	}
	got := readGold[datalake.ProjectCostRow](t, lake, datalake.GoldProjectCost, companyID)
	if len(want) != 2 || len(got) != 2 {
		t.Fatalf("projects: clickhouse=%d gold=%d, want 2 each", len(want), len(got))
	}
	byCode := map[string]datalake.ProjectCostRow{}
	for _, g := range got {
		byCode[g.ProjectCode] = g
	}
	for _, w := range want {
		g, ok := byCode[w.ProjectCode]
		if !ok || uint64(g.TimesheetCount) != w.TimesheetCount || !g.PostedHours.Equal(w.PostedHours) || !g.PostedAmount.Equal(w.PostedAmount) {
			t.Errorf("%s: gold %+v != clickhouse %+v", w.ProjectCode, g, w)
		}
	}
	if a := byCode["PRJ-A"]; a.TimesheetCount != 2 || !a.PostedAmount.Equal(decimal.NewFromInt(1000)) {
		t.Errorf("PRJ-A = %d timesheet / %s, want 2 / 1000", a.TimesheetCount, a.PostedAmount)
	}
}

// TestGold_AssetMaintenanceAgreesWithClickHouse: overdue dihitung terhadap
// tanggal build (sama dengan today() ClickHouse), selisih hari boleh negatif,
// dan jadwal yang berubah jadi COMPLETED sesudah ditulis pertama kali.
func TestGold_AssetMaintenanceAgreesWithClickHouse(t *testing.T) {
	ctx := context.Background()
	lake := testLake(t)
	companyID := uuid.New()
	v1, v2 := time.Now().Add(-time.Hour), time.Now()

	done := "2026-08-14"  // 4 hari setelah jadwal
	early := "2026-08-08" // 2 hari SEBELUM jadwal
	moving := assetRow(companyID, "2026-08-12", "SCHEDULED", nil, t)
	finished := moving
	d := mustDate(t, "2026-08-15")
	finished.Status, finished.CompletedDate = "COMPLETED", &d // selesai sesudah versi 1
	batches := []struct {
		rows []ch.AssetMaintenanceRow
		at   time.Time
	}{
		{[]ch.AssetMaintenanceRow{moving}, v1},
		{[]ch.AssetMaintenanceRow{
			finished,
			assetRow(companyID, "2026-08-10", "COMPLETED", &done, t),
			assetRow(companyID, "2026-08-10", "COMPLETED", &early, t),
			assetRow(companyID, "2026-08-11", "CANCELLED", nil, t),
			assetRow(companyID, "2020-01-05", "SCHEDULED", nil, t), // pasti terlambat
			assetRow(companyID, "2099-03-01", "SCHEDULED", nil, t), // belum jatuh tempo
			assetRow(uuid.New(), "2026-08-10", "COMPLETED", &done, t),
		}, v2},
	}
	for _, b := range batches {
		if err := chClient.InsertAssetMaintenance(ctx, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, assetSourceTable, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range lake.BuildAll(ctx, nil, true).Errors {
		t.Errorf("BuildAll: %s", e)
	}

	want, err := chClient.AssetMaintenanceSummary(ctx, companyID)
	if err != nil {
		t.Fatal(err)
	}
	got := readGold[datalake.AssetMaintenanceMonthlyRow](t, lake, datalake.GoldAssetMaintenanceMonthly, companyID)
	if len(want) != 3 || len(got) != 3 {
		t.Fatalf("months: clickhouse=%d gold=%d, want 3 each", len(want), len(got))
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Month != w.Month || uint64(g.ScheduledCount) != w.ScheduledCount || uint64(g.CompletedCount) != w.CompletedCount ||
			uint64(g.CancelledCount) != w.CancelledCount || uint64(g.OverdueCount) != w.OverdueCount {
			t.Errorf("%s: gold %+v != clickhouse %+v", w.Month, g, w)
		}
		if (g.AvgDelayDays == nil) != (w.AvgDelayDays == nil) || (g.AvgDelayDays != nil && math.Abs(*g.AvgDelayDays-*w.AvgDelayDays) > 0.0001) {
			t.Errorf("%s avg delay gold=%v clickhouse=%v", w.Month, g.AvgDelayDays, w.AvgDelayDays)
		}
	}
	// Agustus: 4 jadwal (satu berubah selesai), 3 selesai, 1 batal; rata-rata (4 + -2 + 3) / 3.
	aug := got[1]
	if aug.ScheduledCount != 4 || aug.CompletedCount != 3 || aug.CancelledCount != 1 || aug.OverdueCount != 0 {
		t.Errorf("Agustus = %+v, want 4 jadwal / 3 selesai / 1 batal / 0 terlambat", aug)
	}
	if aug.AvgDelayDays == nil || math.Abs(*aug.AvgDelayDays-5.0/3) > 0.0001 {
		t.Errorf("Agustus avg delay = %v, want 5/3", aug.AvgDelayDays)
	}
	if got[0].OverdueCount != 1 || got[2].OverdueCount != 0 {
		t.Errorf("overdue 2020 / 2099 = %d / %d, want 1 / 0", got[0].OverdueCount, got[2].OverdueCount)
	}
}

// TestGold_IoTDeviceAgreesWithClickHouse: per (device, jenis), hanya pembacaan
// numerik, dan satu pembacaan yang dikoreksi sesudah ditulis pertama kali.
func TestGold_IoTDeviceAgreesWithClickHouse(t *testing.T) {
	ctx := context.Background()
	lake := testLake(t)
	companyID := uuid.New()
	v1, v2 := time.Now().Add(-time.Hour), time.Now()
	num := func(f float64) *float64 { return &f }
	code := "DEV-" + uuid.NewString()[:6]

	wrong := iotRow(companyID, code, "TEMPERATURE", num(99), "2026-08-01T08:00:00Z")
	fixed := wrong
	fixed.ValueNumeric = num(30.5) // dikoreksi sesudah versi 1 (ReadingID sama)
	batches := []struct {
		rows []ch.IoTReadingRow
		at   time.Time
	}{
		{[]ch.IoTReadingRow{wrong}, v1},
		{[]ch.IoTReadingRow{
			fixed,
			iotRow(companyID, code, "TEMPERATURE", num(34.25), "2026-08-01T09:00:07Z"),
			iotRow(companyID, code, "TEMPERATURE", num(-2.5), "2026-08-01T07:00:00Z"),
			iotRow(companyID, code, "HUMIDITY", num(70), "2026-08-01T09:30:00Z"),
			iotRow(companyID, code, "STATUS", nil, "2026-08-01T10:00:00Z"), // teks: dibuang
			iotRow(uuid.New(), code, "TEMPERATURE", num(1000), "2026-08-01T09:00:00Z"),
		}, v2},
	}
	for _, b := range batches {
		if err := chClient.InsertIoTReadings(ctx, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, iotSourceTable, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range lake.BuildAll(ctx, nil, true).Errors {
		t.Errorf("BuildAll: %s", e)
	}

	want, err := chClient.IoTDeviceSummary(ctx, companyID)
	if err != nil {
		t.Fatal(err)
	}
	got := readGold[datalake.IoTDeviceRow](t, lake, datalake.GoldIoTDevice, companyID)
	if len(want) != 2 || len(got) != 2 {
		t.Fatalf("groups: clickhouse=%d gold=%d, want 2 each", len(want), len(got))
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.DeviceCode != w.DeviceCode || g.ReadingType != w.ReadingType || uint64(g.ReadingCount) != w.ReadingCount {
			t.Errorf("gold %+v != clickhouse %+v", g, w)
			continue
		}
		if !g.MinValue.Equal(*w.MinValue) || !g.MaxValue.Equal(*w.MaxValue) {
			t.Errorf("%s/%s min/max gold=%s/%s clickhouse=%s/%s", g.DeviceCode, g.ReadingType, g.MinValue, g.MaxValue, w.MinValue, w.MaxValue)
		}
		if g.AvgValue == nil || w.AvgValue == nil || math.Abs(*g.AvgValue-*w.AvgValue) > 0.0001 {
			t.Errorf("%s avg gold=%v clickhouse=%v", g.ReadingType, g.AvgValue, w.AvgValue)
		}
		wt, perr := time.Parse("2006-01-02 15:04:05", w.LastReadAt)
		gt, gerr := time.Parse(time.RFC3339, g.LastReadAt)
		if perr != nil || gerr != nil || !wt.Equal(gt) {
			t.Errorf("%s last_read_at gold=%q clickhouse=%q", g.ReadingType, g.LastReadAt, w.LastReadAt)
		}
	}
	// Suhu: 30.5 (hasil koreksi, BUKAN 99), 34.25, -2.5 -> n=3, min -2.5, max 34.25, avg 20.75.
	temp := got[1]
	if temp.ReadingType != "TEMPERATURE" || temp.ReadingCount != 3 ||
		!temp.MinValue.Equal(decimal.RequireFromString("-2.5")) || !temp.MaxValue.Equal(decimal.RequireFromString("34.25")) ||
		temp.AvgValue == nil || math.Abs(*temp.AvgValue-20.75) > 0.0001 {
		t.Errorf("TEMPERATURE = %+v, want n=3 min=-2.5 max=34.25 avg=20.75", temp)
	}
}

// TestGold_HRKPIPeriodAgreesWithClickHouse: rata-rata dan sebaran rating hanya
// dari APPROVED, periode tanpa penilaian disetujui bernilai null (bukan 0), dan
// penilaian yang disetujui sesudah ditulis pertama kali sebagai DRAFT.
func TestGold_HRKPIPeriodAgreesWithClickHouse(t *testing.T) {
	ctx := context.Background()
	lake := testLake(t)
	companyID := uuid.New()
	v1, v2 := time.Now().Add(-time.Hour), time.Now()

	draft := hrKPI(companyID, "2026-07", "DRAFT", 10, "PERLU PERBAIKAN")
	approved := draft
	approved.Status, approved.TotalScore, approved.Rating = "APPROVED", 92.25, "SANGAT BAIK" // disetujui sesudah versi 1
	batches := []struct {
		rows []ch.HRKPIReviewRow
		at   time.Time
	}{
		{[]ch.HRKPIReviewRow{draft}, v1},
		{[]ch.HRKPIReviewRow{
			approved,
			hrKPI(companyID, "2026-07", "APPROVED", 80, "BAIK"),
			hrKPI(companyID, "2026-07", "APPROVED", 60.5, "CUKUP"),
			hrKPI(companyID, "2026-07", "REJECTED", 5, "PERLU PERBAIKAN"),
			hrKPI(companyID, "2026-08", "DRAFT", 70, "BAIK"), // periode tanpa yang disetujui
			hrKPI(uuid.New(), "2026-07", "APPROVED", 100, "SANGAT BAIK"),
		}, v2},
	}
	for _, b := range batches {
		if err := chClient.InsertHRKPIReviews(ctx, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
		if err := lake.WriteJSONLines(ctx, hrKPISourceTable, b.rows, b.at); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range lake.BuildAll(ctx, nil, true).Errors {
		t.Errorf("BuildAll: %s", e)
	}

	want, err := chClient.HRKPISummary(ctx, companyID)
	if err != nil {
		t.Fatal(err)
	}
	got := readGold[datalake.HRKPIPeriodRow](t, lake, datalake.GoldHRKPIPeriod, companyID)
	if len(want) != 2 || len(got) != 2 {
		t.Fatalf("periods: clickhouse=%d gold=%d, want 2 each", len(want), len(got))
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Period != w.Period || uint64(g.ReviewCount) != w.ReviewCount || uint64(g.ApprovedCount) != w.ApprovedCount ||
			uint64(g.SangatBaikCount) != w.SangatBaikCount || uint64(g.BaikCount) != w.BaikCount ||
			uint64(g.CukupCount) != w.CukupCount || uint64(g.PerluPerbaikan) != w.PerluPerbaikan {
			t.Errorf("%s: gold %+v != clickhouse %+v", w.Period, g, w)
		}
		if (g.AvgScore == nil) != (w.AvgScore == nil) || (g.AvgScore != nil && math.Abs(*g.AvgScore-*w.AvgScore) > 0.0001) {
			t.Errorf("%s avg gold=%v clickhouse=%v", w.Period, g.AvgScore, w.AvgScore)
		}
	}
	// Juli: 4 penilaian, 3 disetujui (92.25, 80, 60.5) -> avg 77.583...; DRAFT awal tidak ikut.
	jul := got[0]
	if jul.ReviewCount != 4 || jul.ApprovedCount != 3 || jul.AvgScore == nil || math.Abs(*jul.AvgScore-232.75/3) > 0.0001 {
		t.Errorf("Juli = %+v, want 4 penilaian / 3 disetujui / avg 77.5833", jul)
	}
	if got[1].AvgScore != nil {
		t.Errorf("Agustus avg = %v, want null (belum ada yang disetujui)", *got[1].AvgScore)
	}
}
