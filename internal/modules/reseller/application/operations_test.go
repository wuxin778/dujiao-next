package application

import (
	"context"
	"strings"
	"testing"
	"time"

	resellercontract "github.com/dujiao-next/internal/modules/reseller/contract"

	reportingdomain "github.com/dujiao-next/internal/modules/reporting/domain"
	"github.com/shopspring/decimal"
)

type operationsStoreStub struct {
	overview resellercontract.OperationsOverviewRow
	finance  resellercontract.OperationsFinanceRowSet
	profit []resellercontract.PlatformProfitCurrencyRow
	productRanking []resellercontract.ProductProfitRankingRow
}

func (s operationsStoreStub) GetOverview(startAt, endAt time.Time) (resellercontract.OperationsOverviewRow, error) {
	return s.overview, nil
}

func (s operationsStoreStub) GetFinance(startAt, endAt time.Time) (resellercontract.OperationsFinanceRowSet, error) {
	return s.finance, nil
}

func (s operationsStoreStub) GetPlatformProfit(startAt, endAt time.Time) ([]resellercontract.PlatformProfitCurrencyRow, error) {
	return s.profit, nil
}

func (s operationsStoreStub) GetProductProfitRanking(startAt, endAt time.Time, limit int) ([]resellercontract.ProductProfitRankingRow, error) {
	return s.productRanking, nil
}

func TestResellerOperationsServiceOverviewBuildsAlertsAndFormatsAverage(t *testing.T) {
	svc := NewOperationsService(operationsStoreStub{
		overview: resellercontract.OperationsOverviewRow{
			Lifecycle: resellercontract.OperationsLifecycleRow{
				ProfilesPendingReview:           2,
				DomainsPendingReview:            1,
				ActiveProfilesWithoutSiteConfig: 3,
			},
			Orders: resellercontract.OperationsOrdersRow{
				OrdersTotal:               10,
				PaidOrders:                6,
				ActiveResellersWithOrders: 4,
				SelfDealingBlockedOrders:  1,
			},
		},
	})
	resp, err := svc.GetOverview(context.Background(), reportingdomain.Query{Range: "today", Timezone: "Asia/Shanghai"})
	if err != nil {
		t.Fatalf("GetOverview failed: %v", err)
	}
	if resp.Orders.AveragePaidOrdersPerActiveReseller != "1.50" {
		t.Fatalf("unexpected average: %s", resp.Orders.AveragePaidOrdersPerActiveReseller)
	}
	if len(resp.Alerts) != 4 {
		t.Fatalf("expected four alerts, got %+v", resp.Alerts)
	}
	if !strings.HasSuffix(resp.To, "T23:59:59+08:00") {
		t.Fatalf("expected inclusive end-of-day to timestamp, got %s", resp.To)
	}
}

func TestResellerOperationsServiceFinanceFormatsCurrencyRows(t *testing.T) {
	svc := NewOperationsService(operationsStoreStub{
		finance: resellercontract.OperationsFinanceRowSet{
			PeriodCurrencyRows: []resellercontract.OperationsPeriodCurrencyRow{{
				Currency:       "usd",
				GMVPaid:        decimal.RequireFromString("120"),
				ProfitEarned:   decimal.RequireFromString("30"),
				RefundDeducted: decimal.RequireFromString("4"),
			}},
			CurrentCurrencyRows: []resellercontract.OperationsCurrentCurrencyRow{{
				Currency:              "usd",
				AvailableBalance:      decimal.RequireFromString("26"),
				PendingWithdrawAmount: decimal.RequireFromString("8"),
				PendingWithdrawCount:  1,
			}},
		},
	})
	resp, err := svc.GetFinance(context.Background(), reportingdomain.Query{Range: "today", Timezone: "Asia/Shanghai"})
	if err != nil {
		t.Fatalf("GetFinance failed: %v", err)
	}
	if resp.PeriodCurrencyRows[0].Currency != "USD" || resp.PeriodCurrencyRows[0].GMVPaid != "120.00" {
		t.Fatalf("unexpected period row: %+v", resp.PeriodCurrencyRows[0])
	}
	if resp.CurrentCurrencyRows[0].PendingWithdrawAmount != "8.00" {
		t.Fatalf("unexpected current row: %+v", resp.CurrentCurrencyRows[0])
	}
}

var _ resellercontract.OperationsStore = operationsStoreStub{}


func TestPlatformProfitResponseHidesContributionWhenRefundCostAllocationIsUnknown(t *testing.T) {
	svc := NewOperationsService(operationsStoreStub{profit: []resellercontract.PlatformProfitCurrencyRow{
		{Currency: "USD", OrdersTotal: 1, PaidOrders: 1, GrossPaidAmount: decimal.RequireFromString("100"), RefundedAmount: decimal.RequireFromString("20"), ProductCostAmount: decimal.RequireFromString("40"), ProductCostCoveredOrders: 1, GatewayFeeAmount: decimal.RequireFromString("2")},
	}})
	resp, err := svc.GetPlatformProfit(context.Background(), reportingdomain.Query{Range: "today", Timezone: "UTC"})
	if err != nil { t.Fatalf("GetPlatformProfit: %v", err) }
	if len(resp.CurrencyRows) != 1 { t.Fatalf("want one currency row, got %+v", resp.CurrencyRows) }
	row := resp.CurrencyRows[0]
	if row.ContributionComplete || row.ContributionAmount != nil {
		t.Fatalf("refund without line-level cost allocation must not publish contribution: %+v", row)
	}
}

func TestPlatformProfitResponseHidesContributionWhenCoverageIsIncomplete(t *testing.T) {
	svc := NewOperationsService(operationsStoreStub{profit: []resellercontract.PlatformProfitCurrencyRow{
		{Currency: "usd", OrdersTotal: 2, PaidOrders: 2, GrossPaidAmount: decimal.RequireFromString("100"), RefundedAmount: decimal.RequireFromString("5"), ProductCostAmount: decimal.RequireFromString("40"), ProductCostCoveredOrders: 1, ProductCostUnknownOrders: 1, GatewayFeeAmount: decimal.RequireFromString("2"), ResellerMarginAmount: decimal.RequireFromString("10")},
		{Currency: "eur", OrdersTotal: 1, PaidOrders: 1, GrossPaidAmount: decimal.RequireFromString("50"), ProductCostAmount: decimal.RequireFromString("20"), ProductCostCoveredOrders: 1, GatewayFeeAmount: decimal.RequireFromString("1")},
	}})
	resp, err := svc.GetPlatformProfit(context.Background(), reportingdomain.Query{Range: "today", Timezone: "UTC"})
	if err != nil { t.Fatalf("GetPlatformProfit: %v", err) }
	if len(resp.CurrencyRows) != 2 { t.Fatalf("want two currency rows, got %+v", resp.CurrencyRows) }
	if resp.CurrencyRows[0].Currency != "USD" || resp.CurrencyRows[0].ContributionComplete || resp.CurrencyRows[0].ContributionAmount != nil { t.Fatalf("incomplete contribution must be hidden: %+v", resp.CurrencyRows[0]) }
	if resp.CurrencyRows[1].Currency != "EUR" || !resp.CurrencyRows[1].ContributionComplete || resp.CurrencyRows[1].ContributionAmount == nil || *resp.CurrencyRows[1].ContributionAmount != "29.00" { t.Fatalf("unexpected complete contribution: %+v", resp.CurrencyRows[1]) }
}


func TestProductProfitRankingHidesProfitWhenCostIsUnknown(t *testing.T) {
	svc := NewOperationsService(operationsStoreStub{productRanking: []resellercontract.ProductProfitRankingRow{
		{ProductID: 12, SKUID: 3, Currency: "usd", Orders: 4, Quantity: 7, GrossRevenue: decimal.RequireFromString("70"), ProductCost: decimal.RequireFromString("20"), GrossProfit: decimal.RequireFromString("50"), UnknownCostLines: 1},
		{ProductID: 13, SKUID: 0, Currency: "eur", Orders: 2, Quantity: 2, GrossRevenue: decimal.RequireFromString("30"), ProductCost: decimal.RequireFromString("10"), GrossProfit: decimal.RequireFromString("20")},
	}})
	resp, err := svc.GetProductProfitRanking(context.Background(), reportingdomain.Query{Range: "today", Timezone: "UTC"}, 10)
	if err != nil { t.Fatalf("GetProductProfitRanking: %v", err) }
	if len(resp.Items) != 2 { t.Fatalf("want two ranking rows, got %+v", resp.Items) }
	if resp.Items[0].ProfitComplete || resp.Items[0].GrossProfit != nil { t.Fatalf("unknown cost must hide gross profit: %+v", resp.Items[0]) }
	if !resp.Items[1].ProfitComplete || resp.Items[1].GrossProfit == nil || *resp.Items[1].GrossProfit != "20.00" { t.Fatalf("complete row should expose gross profit: %+v", resp.Items[1]) }
}
