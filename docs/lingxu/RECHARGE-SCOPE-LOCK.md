# Recharge scope lock

The existing recharge business is explicitly out of scope for this Lingxu customization phase.

## Protected areas
- `internal/modules/wallet/**`
- `internal/modules/payment/**`
- Recharge-specific order creation and fulfilment paths in `internal/modules/order/**`
- Existing recharge-related frontend routes, views, components and API methods in both SPAs.
- Payment gateway configuration, callbacks, secrets and live channel settings.

This is a change-control boundary, not a claim that all files in these paths are exclusively recharge code. Shared code must not be changed casually: if a shared type or helper must change, provide a separate impact analysis and prove recharge regression compatibility.

## Required safeguards
- No production payment credentials or customer session credentials in Git.
- No Session/Cookie/password collection as a subscription delivery mechanism.
- Do not enable a payment gateway or supplier adapter as part of this scope.
- Do not change existing recharge retail prices, order states or customer-facing checkout.
- Keep current production site and database untouched during staging work.

## Change review checklist
- [ ] Diff contains no unintended wallet/payment/recharge UI or API changes.
- [ ] Existing recharge tests run and pass.
- [ ] New supplier/procurement tests use mocks or supplier sandbox only.
- [ ] Retail price is not overwritten by supplier sync.
- [ ] Unknown procurement result becomes manual review, not an automatic retry.
- [ ] Production cutover and payment enablement remain separate approvals.
