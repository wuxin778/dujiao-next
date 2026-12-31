# Malong Supplier Integration Assessment

Date: 2026-12-30
Target storefront: https://shop.malong.site/products
Target role: potential upstream supplier for Lingxu AI (not an affiliate/referral channel).

## Public discovery result

The supplied product-list URL could not be fetched by the available public webpage reader. Exact-domain public search found a public social post mentioning `shop.malong.site` and describing it as a shop that lists AI-related digital goods/subscriptions. This is not authoritative proof of the site's operator, product catalogue, API availability, fulfilment method, legal resale rights, or service levels.

Do not infer an API from the storefront URL. Do not scrape authenticated/private pages, bypass access controls, or automate customer-account credential extraction.

## Current Dujiao-Next integration capability

The current `internal/upstream.Adapter` contract requires:
- `Ping`
- `ListCategories`
- `ListProducts`
- `GetProduct`
- `CreateOrder`
- `GetOrder`
- `CancelOrder`
- `DownloadImage`

The current adapter factory only registers `dujiao-next` protocol. A generic HTTP storefront URL cannot be used as an upstream connection without a documented API and a new protocol adapter.

The existing connection UI expects a base URL, API key, API secret and protocol. Credentials are encrypted at rest by the connection application service. Procurement relies on supplier order creation, query, callback and cancellation semantics; catalog mapping expects stable product/SKU identifiers, prices, currency, active state and stock.

## Required supplier capability pack

Request the following from the supplier before coding the adapter:

1. Official API documentation and API base URL (not just the storefront URL).
2. API authentication method, key issuance/rotation procedure and sandbox/test credentials.
3. Product catalogue endpoint: stable product ID, SKU/variant ID, title, description, image URLs, status, price, currency, stock/quota and update timestamp.
4. Quote/price endpoint and rules: whether prices are account-tier specific, whether price can change between quote and purchase, minimum order, rate limits and taxes/fees.
5. Order-create endpoint with an idempotency key and a supplier-side query endpoint for ambiguous timeouts.
6. Order status and fulfilment endpoint/callback. Define whether delivery is a redeem code, subscription activation, account provisioning, API credit, or manual fulfilment.
7. Cancellation/refund endpoint and policy, including partial delivery, invalid code, already-used code, duplicate order and supplier outage.
8. Resale authorization: written permission to resell the exact digital products, regions and channels; brand/marketing restrictions; customer support and refund responsibility.
9. SLA: fulfilment latency, support hours, uptime, incident notification and dispute handling.

Never send the buyer's ChatGPT session cookie, `/api/auth/session` payload, password, MFA code or personal account credentials to the supplier. If the supplier delivers account credentials, treat them as highly sensitive secrets and confirm the supplier has lawful authority to issue and resell them. Prefer legitimate activation codes, OAuth-based activation, or supplier-managed entitlements over sharing personal session tokens.

## Recommended integration sequence

### Phase 0: verify supplier
- Confirm the legal contracting entity and official support contact through a verifiable channel.
- Obtain the capability pack above.
- Run a manual sample purchase with written authorization and confirm what the customer actually receives.
- Compare supplier price, retail price, delivery time, refund rules and expected gross margin.

### Phase 1: adapter, staging only
- Add a distinct protocol such as `malong-api`; do not overload the existing Dujiao-Next adapter.
- Implement only endpoints confirmed by the official documentation.
- Add request signing/authentication, bounded timeouts, rate limiting, structured error mapping and secret redaction.
- Use idempotency for create-order and query-before-retry for ambiguous outcomes.
- Add contract tests using supplier sandbox fixtures; no production orders.
- Do not enable auto-purchase until order query and fulfilment reconciliation pass.

### Phase 2: catalogue pilot
- Import products as drafts with zero stock by default.
- Map supplier product/SKU IDs to local products.
- Configure supplier cost separately from Lingxu retail price.
- Verify prices and stock manually; stale/unknown stock remains unavailable.
- Publish only approved, resale-authorized products.

### Phase 3: controlled fulfilment pilot
- Use synthetic/test orders first.
- Then use a low-value, explicitly approved pilot order.
- Reconcile supplier order, delivered entitlement, customer receipt and refund/cancellation behavior.
- Keep the existing recharge and payment business frozen.

## Current decision

Status: `blocked_pending_supplier_api_pack`.

No adapter code is safe to implement yet. The public storefront URL alone does not establish API contracts or resale permission. Once official docs and test credentials are supplied, implement on `lingxu-commerce-custom`, test in isolated staging, commit and verify every completed change on GitHub. Do not merge or deploy without approval.
