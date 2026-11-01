package datalake

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/shopspring/decimal"
)

// Gold adalah lapisan ketiga: agregat siap-pakai yang dihitung dari Silver,
// bukan dari Bronze. Membaca Bronze langsung akan menghitung baris yang sama
// berkali-kali; itulah alasan Silver ada.
//
// Aturan bisnisnya SENGAJA identik dengan query ClickHouse yang sudah ada
// (MonthlyFinanceSummary, MonthlySalesSummary): dua tempat yang menjawab
// "berapa penjualan bulan ini" dengan dua angka berbeda lebih buruk daripada
// tidak punya salah satunya. gold_test.go membandingkan keduanya angka demi
// angka.
//
// Hanya tiga dataset -- semuanya punya padanan ClickHouse untuk dibandingkan.
// Dataset Gold lain ditambahkan dengan pola yang sama, bersama padanannya.

const goldPrefix = "gold/"

const (
	GoldFinanceMonthly          = "finance_monthly"
	GoldSalesMonthly            = "sales_monthly"
	GoldInventoryMonthly        = "inventory_monthly"
	GoldDowntimeMonthly         = "downtime_monthly"
	GoldOEEMonthly              = "oee_monthly"
	GoldQCMonthly               = "qc_monthly"
	GoldProductionMonthly       = "production_monthly"
	GoldEcommerceMonthly        = "ecommerce_monthly"
	GoldTicketingMonthly        = "ticketing_monthly"
	GoldFleetMonthly            = "fleet_monthly"
	GoldHRLeaveMonthly          = "hr_leave_monthly"
	GoldPayrollPeriod           = "payroll_period"
	GoldPurchasingSupplier      = "purchasing_supplier"
	GoldCRMPipeline             = "crm_pipeline"
	GoldAssetMaintenanceMonthly = "asset_maintenance_monthly"
	GoldIoTDevice               = "iot_device"
	GoldHRKPIPeriod             = "hr_kpi_period"
	GoldProjectCost             = "project_cost"
)

type InventoryMonthlyRow struct {
	CompanyID string          `json:"company_id"`
	Month     string          `json:"month"` // YYYY-MM-01
	StockIn   decimal.Decimal `json:"stock_in"`
	StockOut  decimal.Decimal `json:"stock_out"`
}

type FinanceMonthlyRow struct {
	CompanyID string          `json:"company_id"`
	Month     string          `json:"month"` // YYYY-MM-01
	Revenue   decimal.Decimal `json:"revenue"`
	Expense   decimal.Decimal `json:"expense"`
}

type SalesMonthlyRow struct {
	CompanyID  string          `json:"company_id"`
	Month      string          `json:"month"` // YYYY-MM-01
	SalesValue decimal.Decimal `json:"sales_value"`
}

// DowntimeMonthlyRow: satu baris per (company, bulan, alasan), bukan total
// bulanan, supaya komposisi alasan tidak hilang di Gold.
type DowntimeMonthlyRow struct {
	CompanyID  string `json:"company_id"`
	Month      string `json:"month"` // YYYY-MM-01
	ReasonCode string `json:"reason_code"`
	Minutes    int64  `json:"minutes"`
}

type GoldStats struct {
	Dataset string `json:"dataset"`
	Rows    int    `json:"rows"`
}

func goldKey(dataset string) string { return goldPrefix + dataset + ".jsonl" }

// monthOf mengambil YYYY-MM-01 dari tanggal RFC3339 apa adanya (tanpa
// konversi zona waktu): kolom ClickHouse-nya bertipe Date, jadi tanggal yang
// tertulis di Bronze SUDAH tanggal kalendernya.
func monthOf(date string) (string, bool) {
	if len(date) < 7 || date[4] != '-' {
		return "", false
	}
	return date[:7] + "-01", true
}

// BuildGold menghitung ulang kedua dataset Gold dari Silver yang ada saat
// ini. Silver harus dibangun dulu (BuildAll melakukannya berurutan).
func (c *Client) BuildGold(ctx context.Context) ([]GoldStats, error) {
	fin, err := c.buildFinanceMonthly(ctx)
	if err != nil {
		return nil, err
	}
	sales, err := c.buildSalesMonthly(ctx)
	if err != nil {
		return nil, err
	}
	inv, err := c.buildInventoryMonthly(ctx)
	if err != nil {
		return nil, err
	}
	down, err := c.buildDowntimeMonthly(ctx)
	if err != nil {
		return nil, err
	}
	oee, err := c.buildOEEMonthly(ctx)
	if err != nil {
		return nil, err
	}
	qc, err := c.buildQCMonthly(ctx)
	if err != nil {
		return nil, err
	}
	prod, err := c.buildProductionMonthly(ctx)
	if err != nil {
		return nil, err
	}
	ecom, err := c.buildEcommerceMonthly(ctx)
	if err != nil {
		return nil, err
	}
	tick, err := c.buildTicketingMonthly(ctx)
	if err != nil {
		return nil, err
	}
	fleet, err := c.buildFleetMonthly(ctx)
	if err != nil {
		return nil, err
	}
	leave, err := c.buildHRLeaveMonthly(ctx)
	if err != nil {
		return nil, err
	}
	payroll, err := c.buildPayrollPeriod(ctx)
	if err != nil {
		return nil, err
	}
	purch, err := c.buildPurchasingSupplier(ctx)
	if err != nil {
		return nil, err
	}
	crm, err := c.buildCRMPipeline(ctx)
	if err != nil {
		return nil, err
	}
	projCost, err := c.buildProjectCost(ctx)
	if err != nil {
		return nil, err
	}
	assetM, err := c.buildAssetMaintenanceMonthly(ctx)
	if err != nil {
		return nil, err
	}
	iot, err := c.buildIoTDevice(ctx)
	if err != nil {
		return nil, err
	}
	kpi, err := c.buildHRKPIPeriod(ctx)
	if err != nil {
		return nil, err
	}
	return []GoldStats{
		{Dataset: GoldFinanceMonthly, Rows: fin},
		{Dataset: GoldSalesMonthly, Rows: sales},
		{Dataset: GoldInventoryMonthly, Rows: inv},
		{Dataset: GoldDowntimeMonthly, Rows: down},
		{Dataset: GoldOEEMonthly, Rows: oee},
		{Dataset: GoldQCMonthly, Rows: qc},
		{Dataset: GoldProductionMonthly, Rows: prod},
		{Dataset: GoldEcommerceMonthly, Rows: ecom},
		{Dataset: GoldTicketingMonthly, Rows: tick},
		{Dataset: GoldFleetMonthly, Rows: fleet},
		{Dataset: GoldHRLeaveMonthly, Rows: leave},
		{Dataset: GoldPayrollPeriod, Rows: payroll},
		{Dataset: GoldPurchasingSupplier, Rows: purch},
		{Dataset: GoldCRMPipeline, Rows: crm},
		{Dataset: GoldProjectCost, Rows: projCost},
		{Dataset: GoldAssetMaintenanceMonthly, Rows: assetM},
		{Dataset: GoldIoTDevice, Rows: iot},
		{Dataset: GoldHRKPIPeriod, Rows: kpi},
	}, nil
}

type monthKey struct{ company, month string }

func (c *Client) buildFinanceMonthly(ctx context.Context) (int, error) {
	agg := map[monthKey]*FinanceMonthlyRow{}
	// Silver dibaca sebagai aliran: yang ditahan di memori hanya agregat per
	// bulan, bukan seluruh baris.
	err := c.EachSilver(ctx, "finance_journal_lines", func(l []byte) error {
		var r struct {
			CompanyID    string
			EntryDate    string
			EntryStatus  string
			AccountType  string
			DebitAmount  float64
			CreditAmount float64
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold finance: baris Silver rusak: %w", err)
		}
		// Hanya jurnal POSTED, revenue = kredit akun REVENUE, expense = debit
		// akun EXPENSE -- sama dengan mv_finance_monthly_line_state.
		if r.EntryStatus != "POSTED" {
			return nil
		}
		month, ok := monthOf(r.EntryDate)
		if !ok {
			return nil
		}
		k := monthKey{r.CompanyID, month}
		row := agg[k]
		if row == nil {
			row = &FinanceMonthlyRow{CompanyID: r.CompanyID, Month: month}
			agg[k] = row
		}
		if r.AccountType == "REVENUE" {
			row.Revenue = row.Revenue.Add(decimal.NewFromFloat(r.CreditAmount))
		}
		if r.AccountType == "EXPENSE" {
			row.Expense = row.Expense.Add(decimal.NewFromFloat(r.DebitAmount))
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := sortedMonthKeys(agg)
	var buf bytes.Buffer
	for _, k := range keys {
		row := agg[k]
		row.Revenue, row.Expense = row.Revenue.Round(2), row.Expense.Round(2)
		b, _ := json.Marshal(row)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldFinanceMonthly), buf.Bytes())
}

func (c *Client) buildSalesMonthly(ctx context.Context) (int, error) {
	agg := map[monthKey]*SalesMonthlyRow{}
	err := c.EachSilver(ctx, "sales_order_lines", func(l []byte) error {
		var r struct {
			CompanyID   string
			OrderDate   string
			OrderStatus string
			Amount      float64
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold sales: baris Silver rusak: %w", err)
		}
		// DRAFT belum komitmen, CANCELLED tidak terjadi -- sama dengan
		// MonthlySalesSummary.
		if r.OrderStatus == "DRAFT" || r.OrderStatus == "CANCELLED" {
			return nil
		}
		month, ok := monthOf(r.OrderDate)
		if !ok {
			return nil
		}
		k := monthKey{r.CompanyID, month}
		row := agg[k]
		if row == nil {
			row = &SalesMonthlyRow{CompanyID: r.CompanyID, Month: month}
			agg[k] = row
		}
		row.SalesValue = row.SalesValue.Add(decimal.NewFromFloat(r.Amount))
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := sortedMonthKeys(agg)
	var buf bytes.Buffer
	for _, k := range keys {
		row := agg[k]
		row.SalesValue = row.SalesValue.Round(2)
		b, _ := json.Marshal(row)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldSalesMonthly), buf.Bytes())
}

func (c *Client) buildInventoryMonthly(ctx context.Context) (int, error) {
	agg := map[monthKey]*InventoryMonthlyRow{}
	err := c.EachSilver(ctx, "inventory_movements", func(l []byte) error {
		var r struct {
			CompanyID    string
			MovementDate string
			MovementType string
			Quantity     float64
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold inventory: baris Silver rusak: %w", err)
		}
		// Tanpa kolom status: setiap baris adalah pergerakan yang sudah
		// terjadi. Tipe selain IN/OUT tidak dihitung -- sama dengan
		// MonthlyStockMovementSummary.
		if r.MovementType != "IN" && r.MovementType != "OUT" {
			return nil
		}
		month, ok := monthOf(r.MovementDate)
		if !ok {
			return nil
		}
		k := monthKey{r.CompanyID, month}
		row := agg[k]
		if row == nil {
			row = &InventoryMonthlyRow{CompanyID: r.CompanyID, Month: month}
			agg[k] = row
		}
		q := decimal.NewFromFloat(r.Quantity)
		if r.MovementType == "IN" {
			row.StockIn = row.StockIn.Add(q)
		} else {
			row.StockOut = row.StockOut.Add(q)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := sortedMonthKeys(agg)
	var buf bytes.Buffer
	for _, k := range keys {
		row := agg[k]
		row.StockIn, row.StockOut = row.StockIn.Round(2), row.StockOut.Round(2)
		b, _ := json.Marshal(row)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldInventoryMonthly), buf.Bytes())
}

func sortedMonthKeys[V any](m map[monthKey]V) []monthKey {
	keys := make([]monthKey, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].company != keys[j].company {
			return keys[i].company < keys[j].company
		}
		return keys[i].month < keys[j].month
	})
	return keys
}

// ReadGold mengembalikan baris-baris satu dataset Gold.
func (c *Client) ReadGold(ctx context.Context, dataset string) ([][]byte, error) {
	return c.readLines(ctx, goldKey(dataset))
}

// BuildAll membangun Silver semua fact lalu Gold. Satu fact yang gagal
// dicatat di hasilnya dan TIDAK menghentikan fact lain -- pola yang sama
// dengan RunSync -- tapi Gold tetap dibangun dari Silver yang ada, jadi
// pemanggil harus membaca errors sebelum mempercayai angka Gold.
type BuildResult struct {
	Silver []SilverStats `json:"silver"`
	Gold   []GoldStats   `json:"gold"`
	Errors []string      `json:"errors,omitempty"`
}

// BuildAll: live berisi LiveKeys per fact (boleh nil, atau tanpa entri untuk
// fact tertentu = fact itu tidak dipangkas).
// full=true memaksa build Silver penuh dari seluruh Bronze (lihat BuildSilver).
func (c *Client) BuildAll(ctx context.Context, live map[string]LiveKeys, full bool) BuildResult {
	var res BuildResult
	facts := make([]string, 0, len(SilverFacts))
	for f := range SilverFacts {
		facts = append(facts, f)
	}
	sort.Strings(facts)
	for _, f := range facts {
		s, err := c.BuildSilver(ctx, f, live[f], full)
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("silver %s: %v", f, err))
			continue
		}
		res.Silver = append(res.Silver, s)
	}
	g, err := c.BuildGold(ctx)
	if err != nil {
		res.Errors = append(res.Errors, fmt.Sprintf("gold: %v", err))
	}
	res.Gold = g
	return res
}

func (c *Client) buildDowntimeMonthly(ctx context.Context) (int, error) {
	type key struct{ company, month, reason string }
	agg := map[key]*DowntimeMonthlyRow{}
	err := c.EachSilver(ctx, "production_downtime", func(l []byte) error {
		var r struct {
			CompanyID  string
			RunDate    string
			ReasonCode string
			Minutes    int64
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold downtime: baris Silver rusak: %w", err)
		}
		month, ok := monthOf(r.RunDate)
		if !ok {
			return nil
		}
		k := key{r.CompanyID, month, r.ReasonCode}
		row := agg[k]
		if row == nil {
			row = &DowntimeMonthlyRow{CompanyID: r.CompanyID, Month: month, ReasonCode: r.ReasonCode}
			agg[k] = row
		}
		row.Minutes += r.Minutes
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := make([]key, 0, len(agg))
	for k := range agg {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.company != b.company {
			return a.company < b.company
		}
		if a.month != b.month {
			return a.month < b.month
		}
		return a.reason < b.reason
	})
	var buf bytes.Buffer
	for _, k := range keys {
		b, _ := json.Marshal(agg[k])
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldDowntimeMonthly), buf.Bytes())
}

// OEEMonthlyRow menyimpan komponen yang bisa dijumlahkan (menit, unit) DAN
// persen turunannya. Persen null = tidak bisa dihitung, bukan nol (lihat
// ProductionOEEMonthlySummary).
type OEEMonthlyRow struct {
	CompanyID         string   `json:"company_id"`
	Month             string   `json:"month"` // YYYY-MM-01
	RunCount          int      `json:"run_count"`
	PlannedMinutes    int64    `json:"planned_minutes"`
	DowntimeMinutes   int64    `json:"downtime_minutes"`
	RunTimeMinutes    int64    `json:"run_time_minutes"`
	IdealMinutes      float64  `json:"ideal_minutes"`
	GoodUnits         float64  `json:"good_units"`
	TotalUnits        float64  `json:"total_units"`
	AvailabilityPct   *float64 `json:"availability_pct"`
	PerformancePct    *float64 `json:"performance_pct"`
	QualityPct        *float64 `json:"quality_pct"`
	OEEPct            *float64 `json:"oee_pct"`
	PerformanceCapped bool     `json:"performance_capped"`
}

func pct(fraction float64) *float64 {
	p := math.Round(fraction*100*100) / 100
	return &p
}

func (c *Client) buildOEEMonthly(ctx context.Context) (int, error) {
	agg := map[monthKey]*OEEMonthlyRow{}
	err := c.EachSilver(ctx, "production_oee", func(l []byte) error {
		var r struct {
			CompanyID             string
			RunDate               string
			Status                string
			PlannedMinutes        int64
			DowntimeMinutes       int64
			QuantityGood          float64
			QuantityReject        float64
			IdealCycleTimeMinutes float64
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold oee: baris Silver rusak: %w", err)
		}
		// Hanya run yang sudah ditutup, sama dengan ProductionOEEMonthlySummary.
		if r.Status != "CLOSED" {
			return nil
		}
		month, ok := monthOf(r.RunDate)
		if !ok {
			return nil
		}
		k := monthKey{r.CompanyID, month}
		row := agg[k]
		if row == nil {
			row = &OEEMonthlyRow{CompanyID: r.CompanyID, Month: month}
			agg[k] = row
		}
		row.RunCount++
		row.PlannedMinutes += r.PlannedMinutes
		row.DowntimeMinutes += r.DowntimeMinutes
		// Menit ideal dijumlahkan per baris, bukan dari rata-rata kecepatan.
		row.IdealMinutes += r.IdealCycleTimeMinutes * (r.QuantityGood + r.QuantityReject)
		row.GoodUnits += r.QuantityGood
		row.TotalUnits += r.QuantityGood + r.QuantityReject
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := sortedMonthKeys(agg)
	var buf bytes.Buffer
	for _, k := range keys {
		row := agg[k]
		row.RunTimeMinutes = row.PlannedMinutes - row.DowntimeMinutes
		if row.RunTimeMinutes < 0 {
			row.RunTimeMinutes = 0
		}
		var a, p, q *float64
		var af, pf, qf float64
		if row.PlannedMinutes > 0 {
			af = float64(row.RunTimeMinutes) / float64(row.PlannedMinutes)
			a = pct(af)
		}
		if row.RunTimeMinutes > 0 && row.IdealMinutes > 0 {
			pf = math.Min(row.IdealMinutes/float64(row.RunTimeMinutes), 1.0)
			p = pct(pf)
		}
		if row.TotalUnits > 0 {
			qf = row.GoodUnits / row.TotalUnits
			q = pct(qf)
		}
		// OEE dihitung dari pecahan, bukan dari persen yang sudah dibulatkan.
		if a != nil && p != nil && q != nil {
			row.OEEPct = pct(af * pf * qf)
		}
		row.AvailabilityPct, row.PerformancePct, row.QualityPct = a, p, q
		row.PerformanceCapped = row.IdealMinutes > float64(row.RunTimeMinutes)
		b, _ := json.Marshal(row)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldOEEMonthly), buf.Bytes())
}

// QCMonthlyRow: cacah hasil DAN kuantitas, karena menjawab hal berbeda (lihat
// QCMonthlySummary). Defect rate dihitung dari kuantitas; null = belum ada unit
// yang diinspeksi, bukan 0%.
type QCMonthlyRow struct {
	CompanyID         string          `json:"company_id"`
	Month             string          `json:"month"` // YYYY-MM-01
	InspectionCount   int             `json:"inspection_count"`
	PassCount         int             `json:"pass_count"`
	FailCount         int             `json:"fail_count"`
	PartialCount      int             `json:"partial_count"`
	InspectedQuantity decimal.Decimal `json:"inspected_quantity"`
	FailedQuantity    decimal.Decimal `json:"failed_quantity"`
	DefectRatePct     *float64        `json:"defect_rate_pct"`
}

func (c *Client) buildQCMonthly(ctx context.Context) (int, error) {
	agg := map[monthKey]*QCMonthlyRow{}
	err := c.EachSilver(ctx, "qc_inspections", func(l []byte) error {
		var r struct {
			CompanyID         string
			InspectionDate    string
			Result            string
			InspectedQuantity float64
			FailedQuantity    float64
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold qc: baris Silver rusak: %w", err)
		}
		month, ok := monthOf(r.InspectionDate)
		if !ok {
			return nil
		}
		k := monthKey{r.CompanyID, month}
		row := agg[k]
		if row == nil {
			row = &QCMonthlyRow{CompanyID: r.CompanyID, Month: month}
			agg[k] = row
		}
		row.InspectionCount++
		switch r.Result {
		case "PASS":
			row.PassCount++
		case "FAIL":
			row.FailCount++
		case "PARTIAL":
			row.PartialCount++
		}
		row.InspectedQuantity = row.InspectedQuantity.Add(decimal.NewFromFloat(r.InspectedQuantity))
		row.FailedQuantity = row.FailedQuantity.Add(decimal.NewFromFloat(r.FailedQuantity))
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := sortedMonthKeys(agg)
	var buf bytes.Buffer
	for _, k := range keys {
		row := agg[k]
		row.InspectedQuantity, row.FailedQuantity = row.InspectedQuantity.Round(2), row.FailedQuantity.Round(2)
		if row.InspectedQuantity.IsPositive() {
			rate, _ := row.FailedQuantity.Div(row.InspectedQuantity).Mul(decimal.NewFromInt(100)).Float64()
			row.DefectRatePct = &rate
		}
		b, _ := json.Marshal(row)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldQCMonthly), buf.Bytes())
}

// ProductionMonthlyRow: rencana vs realisasi per bulan, bulan dari
// planned_start_date. Rencana dari SEMUA work order bulan itu; realisasi hanya
// dari yang COMPLETED (quantity_produced WO berjalan belum final). Achievement
// null bila tidak ada rencana, bukan 0%.
type ProductionMonthlyRow struct {
	CompanyID       string          `json:"company_id"`
	Month           string          `json:"month"` // YYYY-MM-01
	WorkOrderCount  int             `json:"work_order_count"`
	CompletedCount  int             `json:"completed_count"`
	QuantityPlanned decimal.Decimal `json:"quantity_planned"`
	QuantityDone    decimal.Decimal `json:"quantity_produced"`
	AchievementPct  *float64        `json:"achievement_pct"`
}

func (c *Client) buildProductionMonthly(ctx context.Context) (int, error) {
	agg := map[monthKey]*ProductionMonthlyRow{}
	err := c.EachSilver(ctx, "production_work_orders", func(l []byte) error {
		var r struct {
			CompanyID        string
			PlannedStartDate string
			Status           string
			QuantityPlanned  float64
			QuantityProduced *float64
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold production: baris Silver rusak: %w", err)
		}
		month, ok := monthOf(r.PlannedStartDate)
		if !ok {
			return nil
		}
		k := monthKey{r.CompanyID, month}
		row := agg[k]
		if row == nil {
			row = &ProductionMonthlyRow{CompanyID: r.CompanyID, Month: month}
			agg[k] = row
		}
		row.WorkOrderCount++
		row.QuantityPlanned = row.QuantityPlanned.Add(decimal.NewFromFloat(r.QuantityPlanned))
		if r.Status == "COMPLETED" {
			row.CompletedCount++
			if r.QuantityProduced != nil {
				row.QuantityDone = row.QuantityDone.Add(decimal.NewFromFloat(*r.QuantityProduced))
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := sortedMonthKeys(agg)
	var buf bytes.Buffer
	for _, k := range keys {
		row := agg[k]
		row.QuantityPlanned, row.QuantityDone = row.QuantityPlanned.Round(2), row.QuantityDone.Round(2)
		if row.QuantityPlanned.IsPositive() {
			rate, _ := row.QuantityDone.Div(row.QuantityPlanned).Mul(decimal.NewFromInt(100)).Float64()
			row.AchievementPct = &rate
		}
		b, _ := json.Marshal(row)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldProductionMonthly), buf.Bytes())
}

// EcommerceMonthlyRow: CANCELLED dibuang, PENDING tetap dihitung (penjualan yang
// sedang berjalan). avg_order_value per ORDER unik, bukan per baris.
type EcommerceMonthlyRow struct {
	CompanyID     string          `json:"company_id"`
	Month         string          `json:"month"` // YYYY-MM-01
	OrderCount    int             `json:"order_count"`
	LineCount     int             `json:"line_count"`
	ItemsSold     decimal.Decimal `json:"items_sold"`
	Revenue       decimal.Decimal `json:"revenue"`
	AvgOrderValue *float64        `json:"avg_order_value"`
}

func (c *Client) buildEcommerceMonthly(ctx context.Context) (int, error) {
	agg := map[monthKey]*EcommerceMonthlyRow{}
	// Order unik per (company, bulan): satu order punya banyak baris. Yang
	// ditahan di memori hanya id order, bukan baris-barisnya.
	orders := map[monthKey]map[string]struct{}{}
	err := c.EachSilver(ctx, "order_items", func(l []byte) error {
		var r struct {
			CompanyID   string
			OrderID     string
			OrderDate   string
			OrderStatus string
			Quantity    float64
			Amount      float64
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold ecommerce: baris Silver rusak: %w", err)
		}
		if r.OrderStatus == "CANCELLED" {
			return nil
		}
		month, ok := monthOf(r.OrderDate)
		if !ok {
			return nil
		}
		k := monthKey{r.CompanyID, month}
		row := agg[k]
		if row == nil {
			row = &EcommerceMonthlyRow{CompanyID: r.CompanyID, Month: month}
			agg[k] = row
			orders[k] = map[string]struct{}{}
		}
		orders[k][r.OrderID] = struct{}{}
		row.LineCount++
		row.ItemsSold = row.ItemsSold.Add(decimal.NewFromFloat(r.Quantity))
		row.Revenue = row.Revenue.Add(decimal.NewFromFloat(r.Amount))
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := sortedMonthKeys(agg)
	var buf bytes.Buffer
	for _, k := range keys {
		row := agg[k]
		row.OrderCount = len(orders[k])
		row.ItemsSold, row.Revenue = row.ItemsSold.Round(2), row.Revenue.Round(2)
		if row.OrderCount > 0 {
			avg, _ := row.Revenue.Div(decimal.NewFromInt(int64(row.OrderCount))).Float64()
			row.AvgOrderValue = &avg
		}
		b, _ := json.Marshal(row)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldEcommerceMonthly), buf.Bytes())
}

// TicketingMonthlyRow: tiket per bulan PEMBUATANNYA. Bulan ditentukan dalam UTC,
// seperti kolom DateTime ClickHouse (server UTC): Bronze menulis waktu dengan
// offset zona asalnya, jadi mengambil awalan "YYYY-MM" dari teksnya akan
// menempatkan tiket 01/09 03:00+07:00 di September padahal ClickHouse
// menghitungnya Agustus.
//
// Lama penyelesaian = selisih BATAS MENIT (dateDiff('minute') ClickHouse), bukan
// detik terlewat dibagi 60: 10:00:59 -> 10:01:01 dihitung 1 menit.
// ResolveMinutes disimpan sebagai jumlah supaya rata-rata bisa dihitung ulang.
type TicketingMonthlyRow struct {
	CompanyID       string   `json:"company_id"`
	Month           string   `json:"month"` // YYYY-MM-01 (UTC)
	TicketCount     int      `json:"ticket_count"`
	ResolvedCount   int      `json:"resolved_count"`
	OpenCount       int      `json:"open_count"`
	UrgentCount     int      `json:"urgent_count"`
	ResolveMinutes  int64    `json:"resolve_minutes_total"`
	AvgResolveHours *float64 `json:"avg_resolve_hours"`
}

func (c *Client) buildTicketingMonthly(ctx context.Context) (int, error) {
	agg := map[monthKey]*TicketingMonthlyRow{}
	err := c.EachSilver(ctx, "tickets", func(l []byte) error {
		var r struct {
			CompanyID  string
			Priority   string
			CreatedAt  time.Time
			ResolvedAt *time.Time
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold ticketing: baris Silver rusak: %w", err)
		}
		created := r.CreatedAt.UTC()
		if created.IsZero() {
			return nil
		}
		month := time.Date(created.Year(), created.Month(), 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
		k := monthKey{r.CompanyID, month}
		row := agg[k]
		if row == nil {
			row = &TicketingMonthlyRow{CompanyID: r.CompanyID, Month: month}
			agg[k] = row
		}
		row.TicketCount++
		if r.Priority == "URGENT" {
			row.UrgentCount++
		}
		if r.ResolvedAt == nil {
			row.OpenCount++
			return nil
		}
		row.ResolvedCount++
		row.ResolveMinutes += r.ResolvedAt.Unix()/60 - created.Unix()/60
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := sortedMonthKeys(agg)
	var buf bytes.Buffer
	for _, k := range keys {
		row := agg[k]
		if row.ResolvedCount > 0 {
			avg := float64(row.ResolveMinutes) / float64(row.ResolvedCount) / 60
			row.AvgResolveHours = &avg
		}
		b, _ := json.Marshal(row)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldTicketingMonthly), buf.Bytes())
}

// FleetMonthlyRow: surat jalan per bulan scheduled_date (kolom Date, jadi
// awalan teks sudah tanggal kalender -- tidak seperti tiket). Lama pengiriman
// hanya untuk yang DELIVERED dan punya dispatched_at + delivered_at, sebagai
// selisih BATAS menit (dateDiff('minute') ClickHouse). Null = belum ada
// pengiriman selesai, bukan 0 jam.
type FleetMonthlyRow struct {
	CompanyID        string   `json:"company_id"`
	Month            string   `json:"month"` // YYYY-MM-01
	TotalDeliveries  int      `json:"total_deliveries"`
	DeliveredCount   int      `json:"delivered_count"`
	CancelledCount   int      `json:"cancelled_count"`
	DurationSamples  int      `json:"duration_samples"`
	DurationMinutes  int64    `json:"duration_minutes_total"`
	AvgDeliveryHours *float64 `json:"avg_delivery_hours"`
}

func (c *Client) buildFleetMonthly(ctx context.Context) (int, error) {
	agg := map[monthKey]*FleetMonthlyRow{}
	err := c.EachSilver(ctx, "delivery_orders", func(l []byte) error {
		var r struct {
			CompanyID     string
			ScheduledDate string
			Status        string
			DispatchedAt  *time.Time
			DeliveredAt   *time.Time
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold fleet: baris Silver rusak: %w", err)
		}
		month, ok := monthOf(r.ScheduledDate)
		if !ok {
			return nil
		}
		k := monthKey{r.CompanyID, month}
		row := agg[k]
		if row == nil {
			row = &FleetMonthlyRow{CompanyID: r.CompanyID, Month: month}
			agg[k] = row
		}
		row.TotalDeliveries++
		switch r.Status {
		case "CANCELLED":
			row.CancelledCount++
		case "DELIVERED":
			row.DeliveredCount++
			if r.DispatchedAt != nil && r.DeliveredAt != nil {
				row.DurationSamples++
				row.DurationMinutes += r.DeliveredAt.Unix()/60 - r.DispatchedAt.Unix()/60
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := sortedMonthKeys(agg)
	var buf bytes.Buffer
	for _, k := range keys {
		row := agg[k]
		if row.DurationSamples > 0 {
			avg := float64(row.DurationMinutes) / float64(row.DurationSamples) / 60
			row.AvgDeliveryHours = &avg
		}
		b, _ := json.Marshal(row)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldFleetMonthly), buf.Bytes())
}

// HRLeaveMonthlyRow: pengajuan cuti per bulan start_date (kolom Date). Jumlah
// pengajuan menghitung SEMUA status (beban administrasi nyata); jumlah HARI
// hanya dari yang APPROVED, karena cuti yang ditolak tidak pernah diambil.
type HRLeaveMonthlyRow struct {
	CompanyID     string `json:"company_id"`
	Month         string `json:"month"` // YYYY-MM-01
	TotalRequests int    `json:"total_requests"`
	ApprovedCount int    `json:"approved_count"`
	AnnualDays    int64  `json:"annual_days"`
	SickDays      int64  `json:"sick_days"`
	UnpaidDays    int64  `json:"unpaid_days"`
	OtherDays     int64  `json:"other_days"`
}

func (c *Client) buildHRLeaveMonthly(ctx context.Context) (int, error) {
	agg := map[monthKey]*HRLeaveMonthlyRow{}
	err := c.EachSilver(ctx, "hr_leave_requests", func(l []byte) error {
		var r struct {
			CompanyID string
			StartDate string
			Status    string
			LeaveType string
			TotalDays int64
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold hr leave: baris Silver rusak: %w", err)
		}
		month, ok := monthOf(r.StartDate)
		if !ok {
			return nil
		}
		k := monthKey{r.CompanyID, month}
		row := agg[k]
		if row == nil {
			row = &HRLeaveMonthlyRow{CompanyID: r.CompanyID, Month: month}
			agg[k] = row
		}
		row.TotalRequests++
		if r.Status != "APPROVED" {
			return nil
		}
		row.ApprovedCount++
		switch r.LeaveType {
		case "ANNUAL":
			row.AnnualDays += r.TotalDays
		case "SICK":
			row.SickDays += r.TotalDays
		case "UNPAID":
			row.UnpaidDays += r.TotalDays
		default:
			row.OtherDays += r.TotalDays
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := sortedMonthKeys(agg)
	var buf bytes.Buffer
	for _, k := range keys {
		b, _ := json.Marshal(agg[k])
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldHRLeaveMonthly), buf.Bytes())
}

// PayrollPeriodRow: per PERIODE payroll (string seperti "2026-08", bukan tanggal),
// hanya run POSTED -- run DRAFT bisa dihapus dan diproses ulang. Kehadiran =
// total hari hadir / total hari kerja seluruh karyawan, bukan rata-rata persen
// per orang. Null = tidak ada hari kerja, bukan 0%.
type PayrollPeriodRow struct {
	CompanyID      string          `json:"company_id"`
	Period         string          `json:"period"`
	EmployeeCount  int             `json:"employee_count"`
	TotalGross     decimal.Decimal `json:"total_gross"`
	TotalDeduction decimal.Decimal `json:"total_deduction"`
	TotalNet       decimal.Decimal `json:"total_net"`
	AvgNet         *float64        `json:"avg_net"`
	WorkingDays    int64           `json:"working_days"`
	PresentDays    int64           `json:"present_days"`
	AttendancePct  *float64        `json:"attendance_pct"`
}

func (c *Client) buildPayrollPeriod(ctx context.Context) (int, error) {
	type key struct{ company, period string }
	agg := map[key]*PayrollPeriodRow{}
	err := c.EachSilver(ctx, "hr_payroll_details", func(l []byte) error {
		var r struct {
			CompanyID      string
			Period         string
			RunStatus      string
			GrossSalary    float64
			TotalDeduction float64
			NetSalary      float64
			WorkingDays    int64
			PresentDays    int64
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold payroll: baris Silver rusak: %w", err)
		}
		if r.RunStatus != "POSTED" {
			return nil
		}
		k := key{r.CompanyID, r.Period}
		row := agg[k]
		if row == nil {
			row = &PayrollPeriodRow{CompanyID: r.CompanyID, Period: r.Period}
			agg[k] = row
		}
		row.EmployeeCount++
		row.TotalGross = row.TotalGross.Add(decimal.NewFromFloat(r.GrossSalary))
		row.TotalDeduction = row.TotalDeduction.Add(decimal.NewFromFloat(r.TotalDeduction))
		row.TotalNet = row.TotalNet.Add(decimal.NewFromFloat(r.NetSalary))
		row.WorkingDays += r.WorkingDays
		row.PresentDays += r.PresentDays
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := make([]key, 0, len(agg))
	for k := range agg {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].company != keys[j].company {
			return keys[i].company < keys[j].company
		}
		return keys[i].period < keys[j].period
	})
	var buf bytes.Buffer
	for _, k := range keys {
		row := agg[k]
		row.TotalGross, row.TotalDeduction, row.TotalNet = row.TotalGross.Round(2), row.TotalDeduction.Round(2), row.TotalNet.Round(2)
		avg, _ := row.TotalNet.Div(decimal.NewFromInt(int64(row.EmployeeCount))).Float64()
		row.AvgNet = &avg
		if row.WorkingDays > 0 {
			att := float64(row.PresentDays) / float64(row.WorkingDays) * 100
			row.AttendancePct = &att
		}
		b, _ := json.Marshal(row)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldPayrollPeriod), buf.Bytes())
}

// PurchasingSupplierRow: belanja per supplier (bukan per bulan), hanya PO yang
// sudah RECEIVED/INVOICED -- DRAFT/CONFIRMED baru rencana. order_count dihitung
// atas PO unik: satu PO dengan banyak baris tetap satu order.
type PurchasingSupplierRow struct {
	CompanyID    string          `json:"company_id"`
	SupplierCode string          `json:"supplier_code"`
	SupplierName string          `json:"supplier_name"`
	OrderCount   int             `json:"order_count"`
	LineCount    int             `json:"line_count"`
	TotalSpend   decimal.Decimal `json:"total_spend"`
}

func (c *Client) buildPurchasingSupplier(ctx context.Context) (int, error) {
	type key struct{ company, supplier string }
	agg := map[key]*PurchasingSupplierRow{}
	orders := map[key]map[string]struct{}{}
	err := c.EachSilver(ctx, "purchasing_order_lines", func(l []byte) error {
		var r struct {
			CompanyID       string
			PurchaseOrderID string
			OrderStatus     string
			SupplierCode    string
			SupplierName    string
			Amount          float64
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold purchasing: baris Silver rusak: %w", err)
		}
		if r.OrderStatus != "RECEIVED" && r.OrderStatus != "INVOICED" {
			return nil
		}
		k := key{r.CompanyID, r.SupplierCode}
		row := agg[k]
		if row == nil {
			row = &PurchasingSupplierRow{CompanyID: r.CompanyID, SupplierCode: r.SupplierCode, SupplierName: r.SupplierName}
			agg[k] = row
			orders[k] = map[string]struct{}{}
		}
		orders[k][r.PurchaseOrderID] = struct{}{}
		row.LineCount++
		row.TotalSpend = row.TotalSpend.Add(decimal.NewFromFloat(r.Amount))
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := make([]key, 0, len(agg))
	for k := range agg {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].company != keys[j].company {
			return keys[i].company < keys[j].company
		}
		return keys[i].supplier < keys[j].supplier
	})
	var buf bytes.Buffer
	for _, k := range keys {
		row := agg[k]
		row.OrderCount = len(orders[k])
		row.TotalSpend = row.TotalSpend.Round(2)
		b, _ := json.Marshal(row)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldPurchasingSupplier), buf.Bytes())
}

// CRMPipelineRow: satu baris per (company, stage), SEMUA stage termasuk WON dan
// LOST (sama dengan CRMPipelineSummary). weighted_amount = amount * probability
// / 100. Urutan stage mengikuti tahap pipeline, bukan abjad.
type CRMPipelineRow struct {
	CompanyID        string          `json:"company_id"`
	Stage            string          `json:"stage"`
	OpportunityCount int             `json:"opportunity_count"`
	TotalAmount      decimal.Decimal `json:"total_amount"`
	WeightedAmount   decimal.Decimal `json:"weighted_amount"`
}

var crmStageOrder = map[string]int{"PROSPECTING": 0, "QUALIFICATION": 1, "PROPOSAL": 2, "NEGOTIATION": 3, "WON": 4, "LOST": 5}

func (c *Client) buildCRMPipeline(ctx context.Context) (int, error) {
	type key struct{ company, stage string }
	agg := map[key]*CRMPipelineRow{}
	err := c.EachSilver(ctx, "opportunities", func(l []byte) error {
		var r struct {
			CompanyID   string
			Stage       string
			Amount      float64
			Probability int32
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold crm: baris Silver rusak: %w", err)
		}
		k := key{r.CompanyID, r.Stage}
		row := agg[k]
		if row == nil {
			row = &CRMPipelineRow{CompanyID: r.CompanyID, Stage: r.Stage}
			agg[k] = row
		}
		amt := decimal.NewFromFloat(r.Amount)
		row.OpportunityCount++
		row.TotalAmount = row.TotalAmount.Add(amt)
		row.WeightedAmount = row.WeightedAmount.Add(amt.Mul(decimal.NewFromInt32(r.Probability)).Div(decimal.NewFromInt(100)))
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := make([]key, 0, len(agg))
	for k := range agg {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].company != keys[j].company {
			return keys[i].company < keys[j].company
		}
		oi, iok := crmStageOrder[keys[i].stage]
		oj, jok := crmStageOrder[keys[j].stage]
		if iok != jok {
			return iok
		}
		if oi != oj {
			return oi < oj
		}
		return keys[i].stage < keys[j].stage
	})
	var buf bytes.Buffer
	for _, k := range keys {
		row := agg[k]
		row.TotalAmount, row.WeightedAmount = row.TotalAmount.Round(2), row.WeightedAmount.Round(2)
		b, _ := json.Marshal(row)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldCRMPipeline), buf.Bytes())
}

// ProjectCostRow: biaya tenaga kerja per proyek, hanya timesheet POSTED -- satu-
// satunya status yang biayanya sudah masuk jurnal finance-service, jadi bisa
// direkonsiliasi dengan GL. DRAFT/APPROVED belum diakui, REJECTED tidak dihitung.
type ProjectCostRow struct {
	CompanyID      string          `json:"company_id"`
	ProjectCode    string          `json:"project_code"`
	ProjectName    string          `json:"project_name"`
	ProjectStatus  string          `json:"project_status"`
	TimesheetCount int             `json:"timesheet_count"`
	PostedHours    decimal.Decimal `json:"posted_hours"`
	PostedAmount   decimal.Decimal `json:"posted_amount"`
}

func (c *Client) buildProjectCost(ctx context.Context) (int, error) {
	type key struct{ company, project string }
	agg := map[key]*ProjectCostRow{}
	err := c.EachSilver(ctx, "timesheets", func(l []byte) error {
		var r struct {
			CompanyID     string
			ProjectCode   string
			ProjectName   string
			ProjectStatus string
			Status        string
			Hours         float64
			Amount        float64
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold project: baris Silver rusak: %w", err)
		}
		if r.Status != "POSTED" {
			return nil
		}
		k := key{r.CompanyID, r.ProjectCode}
		row := agg[k]
		if row == nil {
			row = &ProjectCostRow{CompanyID: r.CompanyID, ProjectCode: r.ProjectCode, ProjectName: r.ProjectName, ProjectStatus: r.ProjectStatus}
			agg[k] = row
		}
		row.TimesheetCount++
		row.PostedHours = row.PostedHours.Add(decimal.NewFromFloat(r.Hours))
		row.PostedAmount = row.PostedAmount.Add(decimal.NewFromFloat(r.Amount))
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := make([]key, 0, len(agg))
	for k := range agg {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].company != keys[j].company {
			return keys[i].company < keys[j].company
		}
		return keys[i].project < keys[j].project
	})
	var buf bytes.Buffer
	for _, k := range keys {
		row := agg[k]
		row.PostedHours, row.PostedAmount = row.PostedHours.Round(2), row.PostedAmount.Round(2)
		b, _ := json.Marshal(row)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldProjectCost), buf.Bytes())
}

// AssetMaintenanceMonthlyRow: jadwal perawatan per bulan scheduled_date.
// overdue_count dihitung terhadap tanggal BUILD (as_of), bukan dibekukan di
// ETL dan bukan tanggal data: sama dengan today() pada
// AssetMaintenanceSummary, tetapi Gold adalah salinan beku, jadi as_of
// dicatat supaya pembaca tahu "terlambat" sejak kapan. avg_delay_days hanya
// dari yang sudah selesai (selisih hari kalender, boleh negatif bila lebih
// awal); null bila belum ada yang selesai.
type AssetMaintenanceMonthlyRow struct {
	CompanyID      string   `json:"company_id"`
	Month          string   `json:"month"` // YYYY-MM-01
	AsOf           string   `json:"as_of"` // YYYY-MM-DD (UTC) saat build
	ScheduledCount int      `json:"scheduled_count"`
	CompletedCount int      `json:"completed_count"`
	CancelledCount int      `json:"cancelled_count"`
	OverdueCount   int      `json:"overdue_count"`
	DelaySamples   int      `json:"delay_samples"`
	DelayDaysTotal int64    `json:"delay_days_total"`
	AvgDelayDays   *float64 `json:"avg_delay_days"`
}

// dayOf mengambil tanggal kalender dari awalan teks kolom Date (lihat monthOf).
func dayOf(date string) (time.Time, bool) {
	if len(date) < 10 {
		return time.Time{}, false
	}
	d, err := time.Parse("2006-01-02", date[:10])
	return d, err == nil
}

func (c *Client) buildAssetMaintenanceMonthly(ctx context.Context) (int, error) {
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	asOf := today.Format("2006-01-02")
	agg := map[monthKey]*AssetMaintenanceMonthlyRow{}
	err := c.EachSilver(ctx, "asset_maintenance", func(l []byte) error {
		var r struct {
			CompanyID     string
			ScheduledDate string
			CompletedDate *string
			Status        string
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold asset maintenance: baris Silver rusak: %w", err)
		}
		month, ok := monthOf(r.ScheduledDate)
		if !ok {
			return nil
		}
		scheduled, ok := dayOf(r.ScheduledDate)
		if !ok {
			return nil
		}
		k := monthKey{r.CompanyID, month}
		row := agg[k]
		if row == nil {
			row = &AssetMaintenanceMonthlyRow{CompanyID: r.CompanyID, Month: month, AsOf: asOf}
			agg[k] = row
		}
		row.ScheduledCount++
		switch r.Status {
		case "COMPLETED":
			row.CompletedCount++
		case "CANCELLED":
			row.CancelledCount++
		default:
			if scheduled.Before(today) {
				row.OverdueCount++
			}
		}
		if r.CompletedDate != nil {
			if done, ok := dayOf(*r.CompletedDate); ok {
				row.DelaySamples++
				row.DelayDaysTotal += int64(done.Sub(scheduled).Hours() / 24)
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := sortedMonthKeys(agg)
	var buf bytes.Buffer
	for _, k := range keys {
		row := agg[k]
		if row.DelaySamples > 0 {
			avg := float64(row.DelayDaysTotal) / float64(row.DelaySamples)
			row.AvgDelayDays = &avg
		}
		b, _ := json.Marshal(row)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldAssetMaintenanceMonthly), buf.Bytes())
}

// IoTDeviceRow: ringkasan pembacaan per (device, jenis pembacaan), bukan per
// device: satu device bisa mengirim suhu dan kelembapan, dan merata-ratakan
// keduanya tidak bermakna. Hanya pembacaan numerik. Nilai dibulatkan ke 4
// desimal PER PEMBACAAN, sama dengan kolom Decimal(15,4) di ClickHouse, supaya
// rata-rata sama persis. last_read_at dalam UTC, presisi detik (kolom
// DateTime).
type IoTDeviceRow struct {
	CompanyID    string          `json:"company_id"`
	DeviceCode   string          `json:"device_code"`
	DeviceType   string          `json:"device_type"`
	ReadingType  string          `json:"reading_type"`
	ReadingCount int64           `json:"reading_count"`
	SumValue     decimal.Decimal `json:"sum_value"`
	AvgValue     *float64        `json:"avg_value"`
	MinValue     decimal.Decimal `json:"min_value"`
	MaxValue     decimal.Decimal `json:"max_value"`
	LastReadAt   string          `json:"last_read_at"`
}

func (c *Client) buildIoTDevice(ctx context.Context) (int, error) {
	type key struct{ company, device, reading string }
	agg := map[key]*IoTDeviceRow{}
	last := map[key]time.Time{}
	err := c.EachSilver(ctx, "iot_readings", func(l []byte) error {
		var r struct {
			CompanyID    string
			DeviceCode   string
			DeviceType   string
			ReadingType  string
			ValueNumeric *float64
			RecordedAt   time.Time
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold iot: baris Silver rusak: %w", err)
		}
		if r.ValueNumeric == nil {
			return nil
		}
		k := key{r.CompanyID, r.DeviceCode, r.ReadingType}
		v := decimal.NewFromFloat(*r.ValueNumeric).Round(4)
		row := agg[k]
		if row == nil {
			row = &IoTDeviceRow{CompanyID: r.CompanyID, DeviceCode: r.DeviceCode, DeviceType: r.DeviceType, ReadingType: r.ReadingType, MinValue: v, MaxValue: v}
			agg[k] = row
		}
		row.ReadingCount++
		row.SumValue = row.SumValue.Add(v)
		if v.LessThan(row.MinValue) {
			row.MinValue = v
		}
		if v.GreaterThan(row.MaxValue) {
			row.MaxValue = v
		}
		if t := r.RecordedAt.UTC().Truncate(time.Second); t.After(last[k]) {
			last[k] = t
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := make([]key, 0, len(agg))
	for k := range agg {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.company != b.company {
			return a.company < b.company
		}
		if a.device != b.device {
			return a.device < b.device
		}
		return a.reading < b.reading
	})
	var buf bytes.Buffer
	for _, k := range keys {
		row := agg[k]
		avg, _ := row.SumValue.Div(decimal.NewFromInt(row.ReadingCount)).Float64()
		row.AvgValue = &avg
		row.LastReadAt = last[k].Format("2006-01-02T15:04:05Z")
		b, _ := json.Marshal(row)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldIoTDevice), buf.Bytes())
}

// HRKPIPeriodRow: penilaian KPI per periode. Rata-rata dan sebaran rating
// HANYA dari penilaian APPROVED (DRAFT belum final, REJECTED dinyatakan tidak
// sah). Skor dibulatkan ke 2 desimal per baris, sama dengan Decimal(6,2) di
// ClickHouse. avg_score null bila belum ada yang disetujui, bukan 0.
type HRKPIPeriodRow struct {
	CompanyID       string   `json:"company_id"`
	Period          string   `json:"period"`
	ReviewCount     int      `json:"review_count"`
	ApprovedCount   int      `json:"approved_count"`
	AvgScore        *float64 `json:"avg_score"`
	SangatBaikCount int      `json:"sangat_baik_count"`
	BaikCount       int      `json:"baik_count"`
	CukupCount      int      `json:"cukup_count"`
	PerluPerbaikan  int      `json:"perlu_perbaikan_count"`
}

func (c *Client) buildHRKPIPeriod(ctx context.Context) (int, error) {
	type key struct{ company, period string }
	agg := map[key]*HRKPIPeriodRow{}
	sums := map[key]decimal.Decimal{}
	err := c.EachSilver(ctx, "hr_kpi_reviews", func(l []byte) error {
		var r struct {
			CompanyID  string
			Period     string
			Status     string
			TotalScore float64
			Rating     string
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return fmt.Errorf("gold hr kpi: baris Silver rusak: %w", err)
		}
		k := key{r.CompanyID, r.Period}
		row := agg[k]
		if row == nil {
			row = &HRKPIPeriodRow{CompanyID: r.CompanyID, Period: r.Period}
			agg[k] = row
		}
		row.ReviewCount++
		if r.Status != "APPROVED" {
			return nil
		}
		row.ApprovedCount++
		sums[k] = sums[k].Add(decimal.NewFromFloat(r.TotalScore).Round(2))
		switch r.Rating {
		case "SANGAT BAIK":
			row.SangatBaikCount++
		case "BAIK":
			row.BaikCount++
		case "CUKUP":
			row.CukupCount++
		case "PERLU PERBAIKAN":
			row.PerluPerbaikan++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	keys := make([]key, 0, len(agg))
	for k := range agg {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].company != keys[j].company {
			return keys[i].company < keys[j].company
		}
		return keys[i].period < keys[j].period
	})
	var buf bytes.Buffer
	for _, k := range keys {
		row := agg[k]
		if row.ApprovedCount > 0 {
			avg, _ := sums[k].Div(decimal.NewFromInt(int64(row.ApprovedCount))).Float64()
			row.AvgScore = &avg
		}
		b, _ := json.Marshal(row)
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return len(keys), c.put(ctx, goldKey(GoldHRKPIPeriod), buf.Bytes())
}
