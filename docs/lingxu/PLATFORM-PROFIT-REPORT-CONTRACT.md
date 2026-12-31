# Platform Profit Report: Read-only Implementation Contract

## Why this is a separate report

The existing `/resellers/operations/finance` endpoint is a reseller operations report. Its paid GMV query is scoped to `reseller_id IS NOT NULL`; its profit figures come from reseller ledger entries. It is not a whole-platform profit report and must not be relabeled as one.

The platform owner report must include both main-site orders and reseller-site orders, while separating reseller distribution margin from platform contribution.

## Confirmed source paths

- Order creation in `internal/modules/order/application/order_service_validate.go` snapshots `sku.CostPriceAmount` into `order_items.cost_price`. The authoritative historical product cost for an order line is therefore the line snapshot, not the current product/SKU table.
- `orders` stores currency, total amount, refunded amount, wallet paid amount, online paid amount, status, paid time, parent relationship and reseller identifiers.
- `payments` stores the payment attempt amount, currency, fee snapshot, fee policy, status, paid time, superseded timestamp and superseding payment ID.
- `reseller_order_snapshots` stores reseller-specific base amount, reseller amount and profit amount.
- `reseller_ledger_entries` stores reseller profit, refund deductions and settlement state.
- `procurement_orders` stores upstream purchase amount/currency and local sell amount for procurement reconciliation; do not add it to item costs if those costs already came from the SKU cost snapshot.
- Affiliate application owns its own commission lifecycle. Include it as a separate metric only after its ledger status and refund reversal rules are explicitly verified.

## API contract proposal

Create a separate owner-only read endpoint, not a change to reseller finance:
- `GET /admin/finance/profit/overview`
- Query parameters use the existing reporting query parser: `range`, `from`, `to`, `tz`.
- Response is grouped by currency. No cross-currency grand total is permitted.
- The endpoint is read-only and must not create, update, confirm or reverse any ledger entry.

Suggested currency row:
- `currency`
- `orders_total`, `paid_orders`
- `gross_paid_amount`
- `refunded_amount`
- `net_collected_amount` (only if the exact order refund and wallet semantics reconcile)
- `product_cost_amount` (eligible orders only)
- `product_cost_covered_orders`, `product_cost_unknown_orders`
- `gateway_fee_amount`, `gateway_fee_unknown_orders`
- `reseller_margin_amount` (separate, sourced from reseller order snapshots)
- `affiliate_commission_amount` (separate; omit until semantics are verified)
- `contribution_before_channel_commissions` (only for fully covered orders with reconciled payment fees/refunds)
- `gross_margin_rate` (nullable when denominator is zero or cost coverage is incomplete)

## Query and aggregation rules

1. Scope all platform orders, not only reseller orders. Exclude deleted records and use the agreed paid statuses.
2. Use one order grain. Parent orders with child orders must not have parent and child monetary amounts summed together. Use child lines for item cost and parent-level payment/refund totals only after proving how the checkout transaction stores them.
3. Use `paid_at` for paid-period reporting, not `created_at`, unless the business explicitly chooses order-created cohort reporting. Keep both dates available in a future cohort report.
4. Product cost is `SUM(order_items.cost_price * quantity)` at the order-item snapshot grain. Any zero/missing cost line makes that order's cost coverage unknown; never interpret it as free inventory.
5. Apply refund amounts once at the order grain. Do not subtract parent refund and child refund amounts together. Do not estimate item-level cost reversals until refund records reliably identify affected order items.
6. Payment fee is from the effective successful payment attempt only. Exclude pending, failed, expired and superseded attempts. If multiple successful payment records exist, surface an exception rather than guessing which fee is authoritative.
7. Keep wallet-funded amounts separate from gateway-paid amounts. Do not apply a gateway fee to wallet-funded amounts by default.
8. Reseller margin is a platform distribution cost/liability and remains a separate line. Do not subtract both `orders.reseller_profit_amount` and the corresponding reseller ledger entry.
9. Do not sum procurement upstream amount into product cost when the SKU cost snapshot already represents that supplier cost. Procurement is a reconciliation and variance source.
10. Report unknown/ambiguous data as explicit exception counts. Never silently coerce unknown amounts to zero.

## Permission and frontend

- Require a dedicated platform finance/report permission. Do not reuse reseller profile or reseller finance permissions by implication.
- Keep the report in a new platform finance view; do not overload `ResellerOperationsDashboard.vue`.
- Display coverage warnings beside profit metrics. Revenue can be displayed even when product cost is unknown, but gross profit must be nullable / labeled incomplete.
- Export should use the same server-side filters and currency grouping as the on-screen report.

## Acceptance tests before implementation is called complete

- Main-site and reseller-site paid orders both appear.
- Parent/child order fixture is counted once.
- One pending + one superseded + one successful payment produces one fee only.
- Wallet-only order produces zero gateway fee.
- A missing/zero item cost produces unknown cost coverage, not 100% margin.
- Partial refund is counted once and does not invent item-level cost reversal.
- Multiple currencies remain separate.
- Reseller margin is not double-subtracted from both order snapshot and reseller ledger.
- Query boundaries respect timezone and use paid time.
- User without platform finance permission receives forbidden response.
- No database writes occur in report execution.

## Out of scope

No changes to checkout, order pricing, product/SKU cost synchronization, payment callbacks, wallet, recharge, refund execution, reseller settlement, affiliate settlement, procurement retry behavior or production data.


## Payment-fee interpretation

The current `payments.fee_amount` is a creation-time fee-policy snapshot, not a processor settlement statement. The API therefore exposes it as `payment_fee_estimate_amount`, not an audited gateway expense. Only `merchant_absorbed` is included as an estimated platform payment cost. `customer_surcharge`, `legacy_customer_surcharge`, and `none` are not subtracted as platform costs. Multiple effective successful attempts, non-empty payment exception codes, missing attempts, or payment/order currency mismatches increment `payment_fee_unknown_orders`. Actual processor settlement fees require settlement/reconciliation data before the report can claim audited net profit.


## Refund contribution gate

Until refund records can be reliably allocated to order lines and the corresponding cost reversal can be computed, any currency row with a positive refunded amount must return `contribution_complete=false` and a null `contribution_amount`. Revenue and refund totals remain visible, but the report must not imply that subtracting the refund while retaining all original item cost is a final contribution figure.


## Parent/child order regression coverage

A repository-level regression test verifies that a paid parent order is counted once for revenue while historical item costs from its child order are rolled up to the parent. This protects the report from parent/child double counting without losing child-level cost snapshots.


## Product/SKU profit ranking endpoint

`GET /admin/finance/profit/products?range=today&timezone=UTC&limit=20` provides a read-only product/SKU ranking for the selected reporting window. The limit is optional (default 20; accepted range 1–100). Rows are grouped by product ID, SKU ID and currency, count distinct parent/root orders, sum quantity, sales revenue and historical order-item cost snapshots. Child-order lines are rolled up to the root order for period filtering and order counts.

Each row includes `unknown_cost_lines` and `profit_complete`. If any line in that product/SKU/currency group has a missing or non-positive cost snapshot, `gross_profit` is null rather than presenting a misleading margin. Rows with complete cost snapshots expose gross profit as sales revenue minus historical product cost. This is product gross profit only; it does not deduct payment fees, reseller margin, refunds, taxes or shared operating expenses. Refunds remain a separate reconciliation concern and are not presented as final net contribution.
