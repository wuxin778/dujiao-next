# Lingxu Finance and Profit Model

## Purpose

Define a conservative, auditable platform-level order profitability model before adding dashboards or settlement writes. This document is additive. It does not change checkout, payment capture, refunds, reseller settlement, affiliate commissions, wallet balances, or any existing financial ledger.

## Existing source-of-truth fields

| Business fact | Existing source | Notes |
|---|---|---|
| Customer order amount | `orders.total_amount` | Final order amount after the pricing/discount process; do not recompute it from current product prices. |
| Refunded amount | `orders.refunded_amount` | Refunds returned to wallet are already represented here; confirm all refund paths before using it as a cash metric. |
| Wallet-funded portion | `orders.wallet_paid_amount` | Not a gateway fee base. |
| Online-funded portion | `orders.online_paid_amount` | Not necessarily identical to a single payment row when payment links are replaced. |
| Product selling-price snapshot | `order_items.unit_price`, `total_price` | Historical order snapshot, not current catalog price. |
| Product cost snapshot | `order_items.cost_price` | Historical cost at order creation; legacy rows may contain zero and must not be treated as zero-cost goods. |
| Payment fee snapshot | `payments.fee_amount`, `fee_rate`, `fixed_fee`, `fee_policy` | Use only the fee snapshot belonging to the effective successful payment. Exclude pending, failed, expired and superseded payment attempts. |
| Reseller margin | `orders.reseller_profit_amount` and `reseller_order_snapshots.profit_amount` | Existing reseller accounting is a separate payout liability / distribution margin. Do not subtract it twice. |
| Affiliate commission | Affiliate commission ledger | Resolve paid/confirmed states and refund reversal behavior before inclusion. |
| Supplier purchase record | `procurement_orders.upstream_amount`, `upstream_currency`, `local_sell_amount` | Operational procurement record; avoid double-counting against order-item cost snapshots. |

## Metric definitions

All calculations are grouped by the order's currency. Never sum different currencies into one total without an explicit, timestamped FX conversion policy.

1. **Paid customer revenue** = eligible paid order amount less order refunds. Use the order's settled paid amount as the base and reconcile wallet and online portions; do not count both the order and payment rows as revenue.
2. **Product cost** = sum of `order_items.cost_price × quantity` for the order. This is a snapshot cost, not a live supplier price lookup.
3. **Product gross profit (provisional)** = paid customer revenue less product cost. This is only publishable when every relevant line has a trustworthy cost snapshot and refund allocation is known.
4. **Gateway fee** = effective successful payment's snapshotted `fee_amount`. Wallet-funded amounts do not incur a gateway fee unless a separate wallet funding fee is explicitly modeled.
5. **Contribution before channel commissions (provisional)** = product gross profit less gateway fees and directly attributable refund/chargeback fees.
6. **Reseller distribution margin** and **affiliate commission** are shown as separate deductions/liabilities. They are not silently netted into product gross profit. The final platform contribution may subtract them only after their ledger semantics and reversal timing are confirmed.
7. **Net profit** is intentionally not defined yet. Taxes, staff/fulfillment overhead, FX gains/losses, supplier rebates, chargebacks, and other operating expenses are not represented consistently enough in the currently inspected source fields.

## Data-quality and eligibility rules

- Exclude unpaid, canceled, expired, deleted, and otherwise non-revenue orders from paid revenue.
- Treat zero/missing cost snapshots as **unknown cost**, not free inventory. Report cost coverage and exclude incomplete orders from gross-profit totals, while still showing their revenue.
- Use immutable order-item snapshots. Never backfill old order costs from today's catalog or supplier price.
- For parent/child orders, choose one aggregation grain. Prefer leaf child orders for item-level cost and revenue, and never add the parent total again.
- Select the effective successful payment, not all historical payment attempts. A replaced or superseded payment must not add a second fee.
- Allocate refunds to order lines using the persisted refund records where available. Until line allocation is reliable, show refunded amount separately and mark item-level gross profit as provisional.
- Keep currencies separate. FX conversion requires an explicit source, rate timestamp, and reporting currency.
- Keep reseller/affiliate ledger entries idempotent and separate from sales revenue. Existing payout ledgers remain the source for payable balances.

## Proposed reporting surface

### Platform owner view
- Paid orders and paid revenue by currency.
- Refunded amount and refund rate.
- Product cost coverage (% of paid orders with complete cost snapshots).
- Product gross profit and gross margin for eligible orders only.
- Gateway fee and contribution before channel commissions.
- Reseller margin and affiliate commission as separate lines.
- Unknown-cost orders, ambiguous payment fees, and unallocated refunds as visible exceptions.

### Operations view
- Supplier cost changes versus historical order cost snapshots.
- Orders with missing/zero cost snapshots.
- Orders whose effective successful payment fee cannot be determined.
- Procurement orders in `needs_review`.
- Refunds without reliable item allocation.

### Reseller view
- Continue using the existing reseller ledger and balance accounts for reseller earnings, pending confirmation, available balance, refunds and withdrawals.
- Do not present reseller ledger profit as platform net profit.

## Safe implementation sequence

1. Read-only reconciliation query and tests against existing order, payment, procurement and ledger records.
2. Add an admin-only, currency-separated report with explicit data coverage and exception counts.
3. Compare report totals against existing payment, refund, reseller and affiliate ledgers on representative fixtures.
4. Only after reconciliation, consider a durable snapshot or accounting journal. No automatic financial posting is part of this phase.

## Decisions intentionally left open

These are business/accounting policy decisions and must not be guessed in code:
- Reporting timezone and default reporting period.
- Reporting/base currency and FX source.
- Whether reseller and affiliate commissions are deducted at order paid, order completed, or ledger confirmation time.
- Refund allocation policy for partial item refunds, bundles, and mixed fulfillment.
- Whether taxes, gateway chargebacks, manual fulfillment costs, and supplier rebates are included in contribution.
- Whether product cost is the upstream purchase amount, the mapped SKU cost snapshot, or a separately reconciled landed cost.

## Safety boundary

This model is reporting-only. It must not mutate orders, order-item snapshots, payment rows, wallet transactions, procurement state, reseller balances, affiliate ledgers, or production data. Recharge, wallet, payment and checkout behavior remain frozen.
