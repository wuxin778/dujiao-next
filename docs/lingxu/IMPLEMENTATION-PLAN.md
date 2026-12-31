# Lingxu AI Commerce implementation plan

Status: active customization branch; based on upstream `main`.
Branch: `lingxu-commerce-custom`.

## Product decision
Build Lingxu AI as a long-lived digital-services commerce platform on Dujiao-Next. Do not replace the upstream core wholesale and do not fork the same capability into duplicate modules. Reuse proven upstream modules, then add only the Lingxu-specific gaps.

## Explicit scope lock: existing recharge business is frozen
This project must not change the current recharge/subscription product flow in this phase. In particular, do not alter:
- recharge/wallet top-up flows or recharge product catalogue;
- existing payment creation, callback, capture, refund, or gateway adapters;
- existing user-facing recharge screens, order creation semantics, pricing or fulfilment;
- existing API paths and response contracts used by recharge flows.

Any future change touching those areas requires a separate proposal, isolated tests and explicit owner approval. New procurement and analytics work must be additive and must not intercept or rewrite recharge orders.

## Verified capabilities already present upstream
Avoid rebuilding these:
- Supplier/site connections, upstream product/SKU mappings and catalogue import.
- Procurement order lifecycle, upstream payload inspection, retry/cancel operations.
- Manual and automatic fulfilment primitives, order risk controls and refund records.
- Dashboard KPIs, sales/profit trend, product ranking and inventory alerts.
- Wholesale/reseller pricing, affiliate attribution/commission/withdrawals.
- Order-level cost snapshots and refund-aware profit calculation.
- Payment provider adapters (present in code; not enabled or configured for Lingxu).

These are code-presence findings from the current repository. They are not a claim that Lingxu production settings, supplier credentials, payment accounts or server deployment are configured.

## Lingxu-specific implementation priorities

### P0 — safe operational foundation
1. Create a dedicated Lingxu configuration and branding layer without modifying upstream recharge semantics.
2. Establish staging environment, separate database and separate secrets.
3. Define product classification: subscription, API credit, software/service, training/consulting.
4. Define supplier contract and product mapping rules: supplier product/SKU IDs, currency, quote timestamp, stock freshness, minimum order, refund policy and delivery mode.
5. Enforce zero available stock when supplier stock is unknown, stale or unmapped. Current storefront safeguard: upstream SKU stock older than 10 minutes, missing a sync timestamp, or timestamped in the future is treated as unavailable; missing/inactive/deleted product mappings also fail closed.
6. Define procurement idempotency and uncertain-result handling: timeout -> `needs_review`; never blindly submit a second purchase.
7. Record operator, timestamps and evidence for manual fulfilment.
8. When an upstream purchase request ends in a transport error or an unclassified supplier response, park it in `needs_review`; do not auto-retry or roll back the local customer order. Automatic retries are limited to explicit safe-to-retry supplier codes (rate limiting / temporary unavailability). An operator must verify the supplier portal before using the manual retry action.

### P1 — financial truth and customer operations
1. Preserve supplier cost and Lingxu retail price as separate values. Added an independent `auto_sync_cost_price` connection option: with retail auto-sync disabled, supplier sync updates converted cost only and leaves the manually managed local retail price untouched. Automatic markup reapplication is also gated by retail auto-sync; explicit manual reapply remains an operator action.
2. Capture cost, currency, FX rate, payment fee, discount, refund, compensation and fulfilment labor cost per order.
3. Reconcile supplier procurement orders against local orders and refund records.
4. Add exception queues for stale quotes, unknown supplier results, partial delivery, failed fulfilment and refund disputes.
5. Track customer source, first purchase, repeat purchase and support outcome, using only consented/necessary data.

### P2 — platform growth
1. Configure reseller/affiliate policies only after margin and refund rules are tested.
2. Add service SKUs for AI setup, training, workflow consulting and website deployment. These are service orders, not disguised subscription credentials.
3. Add management reports for contribution margin, supplier reliability, repeat purchase, refund rate and channel CAC.
4. Add supplier adapters only with written authorization, documented API, sandbox credentials and a defined support/refund SLA.

## Acceptance criteria
- Recharge regression suite passes unchanged.
- No changes to recharge/wallet/payment files in this phase.
- With retail auto-sync disabled, supplier price sync and cost-only sync cannot mutate retail price.
- Unknown or stale supplier stock is not sellable.
- Duplicate procurement request is idempotent.
- Unknown upstream result is routed to manual review and does not trigger automatic duplicate purchase.
- Each delivered order has operator/system attribution and a traceable delivery record.
- Profit reporting reconciles gross revenue, discounts, cost, payment fees, refunds and compensation without double-counting.
- Staging backup and restore rehearsal succeeds before production cutover.

## Release gates
1. Code review and tests on this branch.
2. Deploy only to isolated staging with a new database.
3. Import catalogue as draft/zero-stock first.
4. Run manual fulfilment pilot with synthetic/test orders.
5. Validate financial reconciliation.
6. Owner acceptance before any production DNS, payment or supplier enablement.


## Finance and profitability reporting foundation

- Added `docs/lingxu/FINANCE-PROFIT-MODEL.md` to map the existing order, order-item, payment, procurement, reseller and affiliate financial sources.
- The proposed platform report is read-only and currency-separated. It distinguishes paid revenue, refund amount, snapshot product cost, gateway fee, contribution before channel commissions, reseller margin and affiliate commission.
- Missing historical cost snapshots are unknown, never zero-cost goods. Parent/child orders and superseded payment attempts must not be double-counted.
- Net profit remains undefined until tax, FX, fulfillment overhead, chargeback and commission timing policies are agreed. No financial ledger posting or checkout behavior changes in this phase.


## Next finance implementation gate

- Added `docs/lingxu/PLATFORM-PROFIT-REPORT-CONTRACT.md` after confirming that the existing reseller operations finance endpoint is intentionally reseller-scoped and cannot serve as whole-platform profit reporting.
- Confirmed order creation snapshots SKU cost into `order_items.cost_price`; the report must use that immutable line value and classify zero/missing historical cost as unknown.
- The next implementation must be a separate permission-gated, read-only platform finance endpoint and view. It must include main-site and reseller orders, use paid-time windows, avoid parent/child double counting, select only effective successful payment fees, and show reseller margin separately.
- Acceptance tests and policy checks in the contract are mandatory before profit figures are surfaced as complete.


- Added a read-only platform profit overview endpoint at `GET /admin/finance/profit/overview`, registered behind the existing payment-compliance protected admin group. It returns currency-separated paid-order, refund, historical item-cost coverage, reseller margin and payment-fee snapshot metrics. Contribution is nullable when cost or fee coverage is incomplete.
- Payment fee snapshots are explicitly treated as estimates: only merchant-absorbed fee policy is deducted; customer-surcharge policies are not treated as platform expense. Exceptions and currency mismatches remain visible as unknown counts.
- The admin page is not yet built and CI has not run; do not treat the API as release-ready until tests and permission behavior are verified.


## New supplier candidate: shop.malong.site

- Added `docs/lingxu/MALONG-SUPPLIER-INTEGRATION.md` to record the initial due-diligence result and the required API/resale capability pack.
- The supplied product-list URL is not readable through the public page fetcher. Exact-domain public search only surfaced a public post describing the site as an AI digital-goods shop; this does not prove API availability, operator identity, resale authorization or fulfilment terms.
- Current upstream adapter factory supports only the Dujiao-Next protocol. The storefront URL cannot be connected as a supplier until official API documentation, auth/test credentials, catalogue/SKU, quote, order, status/fulfilment, refund and idempotency contracts are provided.
- Status: `blocked_pending_supplier_api_pack`. Do not scrape private pages, bypass authentication, or pass customer ChatGPT session cookies/passwords/MFA to the supplier. Keep imported products draft/zero-stock until verification and resale permission.


## Platform profit admin UI milestone

- Added a read-only admin page at `/finance/profit`, linked in the reseller management navigation.
- The page calls `GET /admin/finance/profit/overview`, uses the authenticated admin client, and is wrapped by the payment-compliance guard.
- Displays currency-separated paid orders, revenue, refunds, historical product costs and coverage, payment-fee estimates and unknown counts, reseller margin, and contribution only when the backend marks coverage complete.
- This is a first presentation layer, not an accounting statement. Tax, FX, staffing, fulfillment overhead and other operating expenses remain outside the contribution figure.
- Frontend build/type-check and browser verification remain required before release.

- Tightened platform contribution reporting: if a currency row contains refunds, contribution remains null until line-level refund allocation and corresponding cost reversal are supported. Added an application test for this safety gate.


## Product profit ranking milestone

- Added read-only endpoint `GET /admin/finance/profit/products` with date-window filters and bounded `limit` (1–100, default 20).
- Ranking groups product/SKU/currency, rolls child order lines up to the paid root order, counts distinct root orders, and uses historical order-item cost snapshots.
- Missing/non-positive cost lines are surfaced; product gross profit is null for an incomplete group. This is product gross profit only, not final platform contribution.
- Added application and repository regression tests for unknown cost handling and parent/child order aggregation.
- Malong supplier integration remains on hold pending official API and resale authorization.


## Product profit ranking admin page

- Added `/finance/profit/products` admin page with date range and top-N filters.
- Displays product/SKU/currency, distinct root-order count, quantity, revenue, historical cost, gross profit and unknown-cost lines.
- Added frontend API client and response types; route and navigation require `GET:/admin/finance/profit/products`.
- Page is read-only and labels the metric as product gross profit, not platform net profit.
- The page is committed on the development branch but is not deployed. Validate frontend typecheck/build and backend tests before enabling in a live admin.


## 2026-12-31 validation hardening

- Product ranking query now uses the actual persisted `order_items.coupon_discount_amount` column (the model maps `CouponDiscount` to this column). A regression fixture includes a coupon allocation and checks that sales revenue and gross profit are reduced accordingly.
- Ranking now places groups with complete historical cost snapshots ahead of groups with unknown cost, so missing-cost groups cannot appear artificially high because the SQL fallback treated missing cost as zero. Gross profit remains hidden for those groups.
- CI workflow push trigger now includes `lingxu-commerce-custom` so subsequent pushes to this development branch are eligible for the repository's existing CI checks.
- GitHub currently reports no Actions runs and no commit status checks for the branch head. Build/test status therefore remains unverified; do not treat the branch as deploy-ready.


## 2026-12-31 execution log: finance dashboard hardening

Today's working target: make the read-only finance pages safer to inspect and prepare the branch for verifiable test deployment, without changing recharge, payment, checkout or production configuration.

Completed:
- Reviewed the product ranking aggregation against the order-item persistence model and the order creation flow. Confirmed `total_price` already reflects member/promotion/wholesale pricing adjustments and coupon discount is stored separately, so revenue uses `total_price - coupon_discount_amount` rather than subtracting the other discount snapshots a second time.
- Confirmed the repository regression fixture exercises a child order, coupon allocation, historical SKU cost and a missing-cost product row.
- Corrected both platform-profit and product-ranking UI currency formatters: unknown/invalid currencies are now displayed as an amount plus the raw currency label (or "currency to verify"), never silently formatted as USD.
- Kept the reporting pages read-only and retained unknown-cost safeguards.
- All changes committed on `lingxu-commerce-custom`.

Still blocked:
- GitHub Actions currently returns zero workflow runs and zero commit status checks for this repository/branch. The code connector exposes read-only workflow inspection and no workflow-dispatch/write action, so CI cannot be started from this session.
- No server OS, deployment credentials, database connection or confirmed staging target is available in this task context. Do not deploy or modify production until a staging target is established.
- Required validation remains: gofmt, go vet, go test ./..., admin tests/typecheck/build, user frontend tests/build and fullstack release build.


## 2026-12-31 execution log: finance report RBAC correction

- Code review found the new profit report endpoints were registered and the admin menu carried permission keys, but the immutable built-in `finance` role did not include either GET permission. Finance-role users could therefore be blocked from the new pages despite the pages being visible in the intended finance workflow.
- Added explicit read-only policies for `GET /admin/finance/profit/overview` and `GET /admin/finance/profit/products` to the built-in finance role.
- Added authorization regression coverage: finance role is allowed to read both reports; readonly_auditor is denied.
- No write permission was added. No recharge, wallet, payment, checkout, pricing or production configuration changed.
- Tests have been committed but not executed in this environment. CI remains unavailable from the current GitHub connection; verify with `go test ./internal/authz ./internal/app/httpserver` and the full CI workflow before staging.


## 2026-12-31 deployment readiness assessment

### Target and isolation
- Continue replacing the legacy Lingxu AI implementation with Dujiao-Next on `lingxu-commerce-custom`.
- Existing legacy frontend: `lingxu-ai.pages.dev`; existing domain/DNS arrangement: Cloudflare DNS, `tiankong777888.kdns.fr`.
- Keep the legacy site and its Workers backend untouched. Do not repoint DNS or overwrite the Pages project during staging.

### Runtime compatibility
- This repository's release target is a single full-stack Go server on port 8080. The Dockerfile builds admin and customer Vue SPAs, embeds both into the Go binary, and runs the server container.
- A Cloudflare Pages-only static deployment is not a complete deployment target for this application: it does not provide the required long-running Go server and database runtime. Use a separate Linux host/container runtime for the Dujiao-Next server; Cloudflare can remain DNS/proxy/TLS.
- Do not try to publish this Go backend as a static Pages site or point the existing production hostname at an unverified runtime.

### Blocking prerequisites
- Hosting provider, server IP/hostname, Linux distribution/version, and an authorized SSH or provider-console deployment path have not been supplied/confirmed.
- No deployment credential or server session is available to this GitHub repository-editing session.
- The repository currently reports zero GitHub Actions runs. A branch CI workflow exists, but its jobs have not been observed running; tests and image build are therefore not verified.
- The previous legacy Cloudflare Pages V5 deployment failed and must not be mistaken for a successful Dujiao-Next deployment.

### Safe rollout sequence
1. Establish a separate staging host/runtime and staging hostname while preserving the legacy Pages site.
2. Build and test the full-stack Docker image from the exact reviewed branch head.
3. Configure unique production-grade app/JWT/user-JWT secrets, database persistence, Redis/queue as required, uploads/log persistence, trusted proxy ranges, CORS, and a non-default admin path. Never commit secrets.
4. Start Dujiao-Next on an isolated port/host and verify health, customer storefront, admin login, RBAC, order read paths and read-only profit reports.
5. Keep recharge/payment disabled or unchanged until separately authorized and tested; do not import or mutate production customer/order/payment data.
6. Only after staging acceptance, prepare a controlled DNS cutover with rollback to the existing legacy site.

### Current deployment state
- Preparation/documentation only. No server was accessed, no container was started, no DNS or Cloudflare project was changed, and no production deployment occurred.
