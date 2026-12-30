package upstreamhttp

import (
	"testing"
	"time"

	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"

	"github.com/dujiao-next/internal/constants"
)

func TestComputeSKUStockUsesRemainingManualStockWithoutSubtractingLockedAgain(t *testing.T) {
	product := productdomain.Product{FulfillmentType: constants.FulfillmentTypeManual}
	sku := productdomain.ProductSKU{
		ManualStockTotal:  5,
		ManualStockLocked: 4,
	}

	status, quantity := computeSKUStock(product, sku)
	if quantity != 5 {
		t.Fatalf("manual_stock_total already represents remaining stock; quantity want 5 got %d", quantity)
	}
	if status != constants.ProductStockStatusLowStock {
		t.Fatalf("upstream API threshold should classify quantity 5 as low_stock, got %q", status)
	}
}


func TestIsFreshUpstreamStock(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	fresh := now.Add(-5 * time.Minute)
	stale := now.Add(-11 * time.Minute)

	if !isFreshUpstreamStock(&fresh, now) {
		t.Fatal("expected stock synced 5 minutes ago to be fresh")
	}
	if isFreshUpstreamStock(&stale, now) {
		t.Fatal("expected stock synced 11 minutes ago to be stale")
	}
	if isFreshUpstreamStock(nil, now) {
		t.Fatal("expected missing stock timestamp to be stale")
	}
}
