# 棱序 AI Commerce implementation (non-recharge scope)

> Branch: `lingxu-commerce`  
> Baseline: upstream Dujiao-Next `main`  
> Scope: add Lingxu operating model on top of existing commerce capabilities.  
> Explicit exclusion: **do not change the existing recharge / top-up product flow in this phase.**

## 1. What already exists in the verified upstream code

This is not a blank commerce engine. The current upstream already contains substantial implementations:

| Lingxu need | Existing upstream area | Status after source inspection |
|---|---|---|
| Product/SKU catalogue | `internal/modules/catalog/product` | Existing |
| Supplier site connections | `internal/modules/siteconnection` | Existing |
| Supplier product/SKU mapping | `internal/modules/catalog/mapping` | Existing |
| Supplier price conversion and markup | `internal/modules/catalog/mapping/application/pricing.go` | Existing |
| Separate wholesale price tiers | `internal/modules/catalog/product/domain/wholesale_price.go` | Existing |
| Procurement orders and upstream submit | `internal/modules/procurement` | Existing |
| Procurement polling and callbacks | `internal/modules/procurement/application/poll.go`, `callback.go` | Existing |
| Manual fulfilment | `internal/modules/fulfillment` | Existing |
| Order lifecycle/refunds | `internal/modules/order` | Existing |
| Dashboard GMV, cost, fee, profit and margin | `internal/modules/dashboard` | Existing |
| Product ranking with paid amount, cost and profit | dashboard product ranking | Existing |
| Affiliate attribution/commission | `internal/modules/affiliate` | Existing |
| Reseller operations | `internal/modules/reseller` | Existing |

Relevant admin screens already include Products, ProductMappings, SiteConnections, ProcurementOrders, Orders, OrderRefunds, Reconciliation and ResellerOperationsDashboard.

## 2. Lingxu-specific operating rules

1. Supplier purchase cost and Lingxu retail price are separate values. Supplier sync must never silently overwrite the Lingxu retail price.
2. A product without a verified supplier SKU mapping is not purchasable through upstream fulfilment.
3. Unknown or stale supplier stock is treated as zero / unavailable. Never infer stock from a product being listed.
4. Supplier API timeout is an unknown outcome, not proof of failure. Query the original procurement order before retrying.
5. A retry must reuse the existing local order/procurement identity and must not create a second paid procurement.
6. Manual fulfilment must record operator, time, delivered item/reference and customer-visible status.
7. Profit reporting must distinguish paid revenue, procurement cost, payment fee, refunds and refunded cost. Do not call GMV "profit".
8. Service lines (AI training, deployment, workflow consulting) should be separate catalogue categories/products and order types; do not alter the existing recharge catalogue or recharge delivery workflow.
9. Payment channels stay disabled until credentials, merchant account ownership, webhook verification, refund behavior and reconciliation are tested.
10. No customer passwords, browser cookies, Session tokens or other login credentials may be collected or stored.

## 3. Phase 1 configuration and operations (no recharge code changes)

### Product catalogue
- Keep current recharge products and their SKUs untouched.
- Add future AI service products in separate categories such as `AI 技术服务`, `AI 培训`, `企业解决方案`.
- Each non-recharge product must have a clear delivery type: manual or authorized upstream.
- Use the CSV template in `docs/templates/lingxu-service-catalog.csv` for review/import preparation only; it is not an automatic importer.

### Supplier setup
- Create one site connection per verified supplier account/API.
- Map local product to upstream product and each local SKU to the exact upstream SKU.
- Record supplier quote/currency and last verified stock time.
- Keep supplier integration disabled until official API documentation, authorization and sandbox credentials are verified.

### Order exception handling
- `pending`: not paid; do not procure.
- `paid`: payment is confirmed; prepare fulfilment/procurement.
- `fulfilling`: accepted by the fulfilment/procurement process.
- `待核查 / review`: supplier result is ambiguous or reconciliation is required; do not blindly retry.
- `delivered`: fulfilment record exists and the promised service/item was delivered.
- `refund pending / refunded`: refund must be reconciled with provider and local ledger.
- The exact persisted status values must remain those defined by the upstream application; the labels above describe the operating meaning, not new enum values.

### Finance
Review the dashboard's paid GMV, cost, payment fee, profit and margin together. Reconcile refunds and procurement costs before using the figures for management decisions. Product rankings already expose paid amount, cost and profit.

## 4. Phase 2 custom development backlog

Only implement gaps after validating the upstream behavior in a staging environment:

- Supplier quote history with effective dates and manual approval before price updates.
- A visible supplier stock freshness badge and an automatic fail-closed rule for stale stock.
- An exception queue for ambiguous procurement outcomes, with safe query-before-retry actions.
- Manual service fulfilment records with structured proof and operator attribution.
- Contribution-margin report by product, supplier, channel and service line, with refunds and fees reconciled.
- Customer source and repeat-purchase report, without collecting unnecessary personal data.
- Separate AI service catalogue and service-delivery templates, independent of recharge items.

## 5. Acceptance tests before production

- Product retail price does not change when supplier cost/stock sync runs.
- Unmapped SKU and unverified stock cannot be purchased.
- Parallel order requests do not create duplicate procurement.
- Upstream timeout enters an inspectable ambiguous/review path; no blind duplicate submission.
- Callback and poll racing each other produces one fulfilment only.
- Manual fulfilment is auditable and cannot be marked delivered without required fields.
- Refunds reconcile to order, procurement cost and payment-fee records.
- Product profit report agrees with order-level profit calculation.
- Existing recharge products, SKUs, prices, order creation, delivery and refund flows have unchanged behavior (regression baseline).
- Payment and supplier channels remain disabled in staging until separately approved.

## 6. Deployment boundary

This branch is development-only. It does not deploy, alter DNS, touch the existing site, connect production credentials or migrate production data. Server OS/access and supplier authorization remain unverified. Use an isolated staging environment and backup/restore rehearsal before any production cutover.
