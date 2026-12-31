package gormstore

import (
	"testing"
	"time"

	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"

	resellerdomain "github.com/dujiao-next/internal/modules/reseller/domain"
	resellercontract "github.com/dujiao-next/internal/modules/reseller/contract"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func seedResellerOperationsOrder(t *testing.T, db *gorm.DB, profile resellerdomain.Profile, orderNo string, status string, amount string, createdAt time.Time) orderdomain.Order {
	t.Helper()
	order := orderdomain.Order{
		OrderNo:              orderNo,
		Status:               status,
		Currency:             "USD",
		TotalAmount:          money.FromDecimal(decimal.RequireFromString(amount)),
		ResellerProfitAmount: money.FromDecimal(decimal.RequireFromString("0")),
		ResellerID:           &profile.ID,
		CreatedAt:            createdAt,
	}
	if err := db.Create(&order).Error; err != nil {
		t.Fatalf("create reseller operations order failed: %v", err)
	}
	return order
}

func TestResellerOperationsRepositoryOverviewAggregatesLifecycleAndOrders(t *testing.T) {
	db := openResellerAccountingRepoTestDB(t)
	repo := New(db)
	active := seedResellerAccountingProfileWithEmail(t, db, "active-ops@example.test")
	pending := seedResellerAccountingProfileWithEmail(t, db, "pending-ops@example.test")
	pending.Status = resellerdomain.ProfileStatusPendingReview
	if err := db.Save(&pending).Error; err != nil {
		t.Fatalf("save pending profile failed: %v", err)
	}
	frozen := seedResellerAccountingProfileWithEmail(t, db, "frozen-ops@example.test")
	frozen.SettlementStatus = resellerdomain.SettlementStatusFrozen
	if err := db.Save(&frozen).Error; err != nil {
		t.Fatalf("save frozen profile failed: %v", err)
	}
	now := time.Now().UTC()
	seedResellerOperationsOrder(t, db, active, "ROPS-PAID-1", constants.OrderStatusPaid, "100.00", now.Add(-time.Hour))
	seedResellerOperationsOrder(t, db, active, "ROPS-PENDING-1", constants.OrderStatusPendingPayment, "80.00", now.Add(-time.Hour))
	seedResellerOperationsOrder(t, db, frozen, "ROPS-COMPLETE-1", constants.OrderStatusCompleted, "90.00", now.Add(-time.Hour))
	if err := db.Create(&resellerdomain.Domain{
		ResellerID:         active.ID,
		Domain:             "ops.example.test",
		Type:               resellerdomain.DomainTypeCustom,
		VerificationStatus: resellerdomain.DomainVerificationVerified,
		Status:             resellerdomain.DomainStatusActive,
	}).Error; err != nil {
		t.Fatalf("create domain failed: %v", err)
	}
	if err := db.Create(&resellerdomain.SiteConfig{ResellerID: active.ID, SiteName: "Active Ops"}).Error; err != nil {
		t.Fatalf("create site config failed: %v", err)
	}
	snapshot := resellerdomain.OrderSnapshot{
		OrderID:           9901,
		ResellerID:        active.ID,
		Currency:          "USD",
		ProfitEligible:    false,
		ProfitBlockReason: "self_dealing_owner",
		CreatedAt:         now.Add(-time.Hour),
	}
	if err := db.Create(&snapshot).Error; err != nil {
		t.Fatalf("create self dealing snapshot failed: %v", err)
	}
	if err := db.Model(&resellerdomain.OrderSnapshot{}).Where("id = ?", snapshot.ID).Update("profit_eligible", false).Error; err != nil {
		t.Fatalf("force profit eligible false failed: %v", err)
	}

	row, err := repo.GetOverview(now.Add(-24*time.Hour), now.Add(time.Hour))
	if err != nil {
		t.Fatalf("GetOverview failed: %v", err)
	}
	if row.Lifecycle.ProfilesTotal != 3 || row.Lifecycle.ProfilesPendingReview != 1 || row.Lifecycle.ProfilesSettlementFrozen != 1 {
		t.Fatalf("unexpected lifecycle row: %+v", row.Lifecycle)
	}
	if row.Lifecycle.DomainsActive != 1 || row.Lifecycle.SiteConfigsTotal != 1 || row.Lifecycle.ActiveProfilesWithoutSiteConfig != 1 {
		t.Fatalf("unexpected domain/site config row: %+v", row.Lifecycle)
	}
	if row.Orders.OrdersTotal != 3 || row.Orders.PaidOrders != 2 || row.Orders.SelfDealingBlockedOrders != 1 {
		t.Fatalf("unexpected orders row: %+v", row.Orders)
	}
}

func TestResellerOperationsRepositoryFinanceSplitsPeriodAndCurrentCurrencyRows(t *testing.T) {
	db := openResellerAccountingRepoTestDB(t)
	repo := New(db)
	profile := seedResellerAccountingProfileWithEmail(t, db, "finance-ops@example.test")
	now := time.Now().UTC()
	seedResellerOperationsOrder(t, db, profile, "ROPS-FIN-PAID", constants.OrderStatusPaid, "120.00", now.Add(-time.Hour))
	if err := db.Create(&resellerdomain.LedgerEntry{
		ResellerID:     profile.ID,
		Type:           resellerdomain.LedgerTypeOrderProfit,
		Amount:         money.FromDecimal(decimal.RequireFromString("30.00")),
		Currency:       "USD",
		IdempotencyKey: "ops-profit-1",
		Status:         resellerdomain.LedgerStatusAvailable,
		CreatedAt:      now.Add(-time.Hour),
	}).Error; err != nil {
		t.Fatalf("create profit ledger failed: %v", err)
	}
	if err := db.Create(&resellerdomain.LedgerEntry{
		ResellerID:     profile.ID,
		Type:           resellerdomain.LedgerTypeRefundDeduct,
		Amount:         money.FromDecimal(decimal.RequireFromString("-4.00")),
		Currency:       "USD",
		IdempotencyKey: "ops-refund-1",
		Status:         resellerdomain.LedgerStatusAvailable,
		CreatedAt:      now.Add(-time.Hour),
	}).Error; err != nil {
		t.Fatalf("create refund ledger failed: %v", err)
	}
	if err := db.Create(&resellerdomain.BalanceAccount{
		ResellerID:           profile.ID,
		Currency:             "USD",
		Status:               resellerdomain.BalanceStatusNormal,
		AvailableAmountCache: money.FromDecimal(decimal.RequireFromString("26.00")),
		LockedAmountCache:    money.FromDecimal(decimal.RequireFromString("8.00")),
		NegativeAmountCache:  money.FromDecimal(decimal.Zero),
		LastLedgerEntryID:    0,
	}).Error; err != nil {
		t.Fatalf("create balance failed: %v", err)
	}
	if err := db.Create(&resellerdomain.WithdrawRequest{
		ResellerID: profile.ID,
		Amount:     money.FromDecimal(decimal.RequireFromString("8.00")),
		Currency:   "USD",
		Channel:    "USDT",
		Account:    "Tops",
		Status:     resellerdomain.WithdrawStatusPending,
	}).Error; err != nil {
		t.Fatalf("create withdraw failed: %v", err)
	}

	rows, err := repo.GetFinance(now.Add(-24*time.Hour), now.Add(time.Hour))
	if err != nil {
		t.Fatalf("GetFinance failed: %v", err)
	}
	if len(rows.PeriodCurrencyRows) != 1 || rows.PeriodCurrencyRows[0].Currency != "USD" {
		t.Fatalf("unexpected period rows: %+v", rows.PeriodCurrencyRows)
	}
	period := rows.PeriodCurrencyRows[0]
	if !period.GMVPaid.Equal(decimal.RequireFromString("120.00")) || !period.ProfitEarned.Equal(decimal.RequireFromString("30.00")) || !period.RefundDeducted.Equal(decimal.RequireFromString("4.00")) {
		t.Fatalf("unexpected period money row: %+v", period)
	}
	current := rows.CurrentCurrencyRows[0]
	if current.PendingWithdrawCount != 1 || !current.PendingWithdrawAmount.Equal(decimal.RequireFromString("8.00")) || !current.AvailableBalance.Equal(decimal.RequireFromString("26.00")) {
		t.Fatalf("unexpected current money row: %+v", current)
	}
}


func TestPlatformProfitUsesPaidMainSiteOrdersAndHistoricalCostSnapshots(t *testing.T) {
	db := openResellerAccountingRepoTestDB(t)
	if err := db.AutoMigrate(&orderdomain.OrderItem{}); err != nil { t.Fatalf("migrate order items: %v", err) }
	repo := New(db)
	now := time.Now().UTC()
	order := orderdomain.Order{
		OrderNo: "PLATFORM-PROFIT-1", Status: constants.OrderStatusPaid, Currency: "USD",
		TotalAmount: money.FromDecimal(decimal.RequireFromString("10.00")),
		OnlinePaidAmount: money.FromDecimal(decimal.RequireFromString("10.00")),
		RefundedAmount: money.FromDecimal(decimal.RequireFromString("1.00")),
		PaidAt: &now, CreatedAt: now,
	}
	if err := db.Create(&order).Error; err != nil { t.Fatalf("create order: %v", err) }
	item := orderdomain.OrderItem{OrderID: order.ID, ProductID: 1, SKUID: 1, CostPrice: money.FromDecimal(decimal.RequireFromString("5.00")), Quantity: 2}
	if err := db.Create(&item).Error; err != nil { t.Fatalf("create item: %v", err) }
	payment := paymentdomain.Payment{OrderID: order.ID, ChannelID: 1, ProviderType: "official", ChannelType: "alipay", InteractionMode: "qr", Amount: money.FromDecimal(decimal.RequireFromString("10.00")), FeeAmount: money.FromDecimal(decimal.RequireFromString("0.50")), FeePolicy: constants.PaymentFeePolicyMerchantAbsorbed, Currency: "USD", Status: constants.PaymentStatusSuccess, PaidAt: &now}
	if err := db.Create(&payment).Error; err != nil { t.Fatalf("create payment: %v", err) }

	rows, err := repo.GetPlatformProfit(now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil { t.Fatalf("GetPlatformProfit: %v", err) }
	if len(rows) != 1 { t.Fatalf("want one currency row, got %+v", rows) }
	row := rows[0]
	if row.Currency != "USD" || row.OrdersTotal != 1 || row.PaidOrders != 1 { t.Fatalf("unexpected order totals: %+v", row) }
	if !row.GrossPaidAmount.Equal(decimal.RequireFromString("10.00")) || !row.RefundedAmount.Equal(decimal.RequireFromString("1.00")) { t.Fatalf("unexpected revenue/refund: %+v", row) }
	if !row.ProductCostAmount.Equal(decimal.RequireFromString("10.00")) || row.ProductCostCoveredOrders != 1 || row.ProductCostUnknownOrders != 0 { t.Fatalf("unexpected cost coverage: %+v", row) }
	if !row.GatewayFeeAmount.Equal(decimal.RequireFromString("0.50")) || row.GatewayFeeUnknownOrders != 0 { t.Fatalf("unexpected payment fee: %+v", row) }
}

func TestPlatformProfitTreatsMissingCostAndDuplicateSuccessfulPaymentsAsUnknown(t *testing.T) {
	db := openResellerAccountingRepoTestDB(t)
	if err := db.AutoMigrate(&orderdomain.OrderItem{}); err != nil { t.Fatalf("migrate order items: %v", err) }
	repo := New(db)
	now := time.Now().UTC()
	order := orderdomain.Order{OrderNo: "PLATFORM-PROFIT-UNKNOWN", Status: constants.OrderStatusPaid, Currency: "EUR", TotalAmount: money.FromDecimal(decimal.RequireFromString("20")), OnlinePaidAmount: money.FromDecimal(decimal.RequireFromString("20")), PaidAt: &now, CreatedAt: now}
	if err := db.Create(&order).Error; err != nil { t.Fatalf("create order: %v", err) }
	item := orderdomain.OrderItem{OrderID: order.ID, ProductID: 2, SKUID: 2, Quantity: 1}
	if err := db.Create(&item).Error; err != nil { t.Fatalf("create item: %v", err) }
	for i := 0; i < 2; i++ {
		payment := paymentdomain.Payment{OrderID: order.ID, ChannelID: uint(i+1), ProviderType: "official", ChannelType: "alipay", InteractionMode: "qr", Amount: money.FromDecimal(decimal.RequireFromString("20")), FeeAmount: money.FromDecimal(decimal.RequireFromString("0.20")), FeePolicy: constants.PaymentFeePolicyMerchantAbsorbed, Currency: "EUR", Status: constants.PaymentStatusSuccess, PaidAt: &now}
		if err := db.Create(&payment).Error; err != nil { t.Fatalf("create payment: %v", err) }
	}
	rows, err := repo.GetPlatformProfit(now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil { t.Fatalf("GetPlatformProfit: %v", err) }
	if len(rows) != 1 { t.Fatalf("want one currency row, got %+v", rows) }
	if rows[0].ProductCostUnknownOrders != 1 || rows[0].GatewayFeeUnknownOrders != 1 { t.Fatalf("unknowns must be surfaced, got %+v", rows[0]) }
}


func TestPlatformProfitCountsParentOrderOnceAndIncludesChildItemCosts(t *testing.T) {
	db := openResellerAccountingRepoTestDB(t)
	if err := db.AutoMigrate(&orderdomain.OrderItem{}); err != nil {
		t.Fatalf("migrate order items: %v", err)
	}
	repo := New(db)
	now := time.Now().UTC()
	parent := orderdomain.Order{
		OrderNo: "PLATFORM-PARENT-1", Status: constants.OrderStatusPaid, Currency: "USD",
		TotalAmount: money.FromDecimal(decimal.RequireFromString("30.00")),
		OnlinePaidAmount: money.FromDecimal(decimal.RequireFromString("30.00")),
		PaidAt: &now, CreatedAt: now,
	}
	if err := db.Create(&parent).Error; err != nil {
		t.Fatalf("create parent order: %v", err)
	}
	child := orderdomain.Order{
		OrderNo: "PLATFORM-CHILD-1", ParentID: &parent.ID, Status: constants.OrderStatusPaid, Currency: "USD",
		TotalAmount: money.FromDecimal(decimal.RequireFromString("30.00")),
		OnlinePaidAmount: money.FromDecimal(decimal.RequireFromString("30.00")),
		PaidAt: &now, CreatedAt: now,
	}
	if err := db.Create(&child).Error; err != nil {
		t.Fatalf("create child order: %v", err)
	}
	item := orderdomain.OrderItem{
		OrderID: child.ID, ProductID: 3, SKUID: 3,
		CostPrice: money.FromDecimal(decimal.RequireFromString("5.00")), Quantity: 2,
	}
	if err := db.Create(&item).Error; err != nil {
		t.Fatalf("create child order item: %v", err)
	}

	rows, err := repo.GetPlatformProfit(now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil {
		t.Fatalf("GetPlatformProfit: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("want one currency row, got %+v", rows)
	}
	row := rows[0]
	if row.OrdersTotal != 1 || row.PaidOrders != 1 {
		t.Fatalf("parent and child must count as one report order: %+v", row)
	}
	if !row.GrossPaidAmount.Equal(decimal.RequireFromString("30.00")) {
		t.Fatalf("parent order revenue must not be double-counted: %s", row.GrossPaidAmount)
	}
	if !row.ProductCostAmount.Equal(decimal.RequireFromString("10.00")) || row.ProductCostCoveredOrders != 1 {
		t.Fatalf("child item historical cost must roll up to parent: %+v", row)
	}
}


func TestProductProfitRankingAggregatesParentChildItemsAndFlagsUnknownCost(t *testing.T) {
	db := openResellerAccountingRepoTestDB(t)
	if err := db.AutoMigrate(&orderdomain.OrderItem{}); err != nil {
		t.Fatalf("migrate order items: %v", err)
	}
	repo := New(db)
	now := time.Now().UTC()
	parent := orderdomain.Order{
		OrderNo: "PRODUCT-RANK-PARENT", Status: constants.OrderStatusPaid, Currency: "USD",
		TotalAmount: money.FromDecimal(decimal.RequireFromString("50")),
		OnlinePaidAmount: money.FromDecimal(decimal.RequireFromString("50")),
		PaidAt: &now, CreatedAt: now,
	}
	if err := db.Create(&parent).Error; err != nil { t.Fatalf("create parent: %v", err) }
	child := orderdomain.Order{
		OrderNo: "PRODUCT-RANK-CHILD", ParentID: &parent.ID, Status: constants.OrderStatusPaid, Currency: "USD",
		TotalAmount: money.FromDecimal(decimal.RequireFromString("50")),
		OnlinePaidAmount: money.FromDecimal(decimal.RequireFromString("50")),
		PaidAt: &now, CreatedAt: now,
	}
	if err := db.Create(&child).Error; err != nil { t.Fatalf("create child: %v", err) }
	items := []orderdomain.OrderItem{
		{OrderID: child.ID, ProductID: 21, SKUID: 4, TotalPrice: money.FromDecimal(decimal.RequireFromString("30")), CouponDiscount: money.FromDecimal(decimal.RequireFromString("2")), CostPrice: money.FromDecimal(decimal.RequireFromString("8")), Quantity: 2},
		{OrderID: child.ID, ProductID: 22, SKUID: 0, TotalPrice: money.FromDecimal(decimal.RequireFromString("20")), CostPrice: money.FromDecimal(decimal.Zero), Quantity: 1},
	}
	for i := range items {
		if err := db.Create(&items[i]).Error; err != nil { t.Fatalf("create item: %v", err) }
	}
	rows, err := repo.GetProductProfitRanking(now.Add(-time.Hour), now.Add(time.Hour), 10)
	if err != nil { t.Fatalf("GetProductProfitRanking: %v", err) }
	if len(rows) != 2 { t.Fatalf("want two product rows, got %+v", rows) }
	byProduct := map[uint]resellercontract.ProductProfitRankingRow{}
	for _, row := range rows { byProduct[row.ProductID] = row }
	known := byProduct[21]
	if known.Orders != 1 || known.Quantity != 2 || !known.GrossRevenue.Equal(decimal.RequireFromString("28")) || !known.ProductCost.Equal(decimal.RequireFromString("16")) || !known.GrossProfit.Equal(decimal.RequireFromString("12")) || known.UnknownCostLines != 0 {
		t.Fatalf("unexpected known product ranking row: %+v", known)
	}
	unknown := byProduct[22]
	if unknown.Orders != 1 || unknown.UnknownCostLines != 1 || !unknown.GrossRevenue.Equal(decimal.RequireFromString("20")) {
		t.Fatalf("unexpected unknown-cost product ranking row: %+v", unknown)
	}
}
