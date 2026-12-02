# Upgrading to v1.5.0

The module path is still `github.com/4379711/amz-sdk`. Update calls to the retired APIs when upgrading the SDK.

```bash
go get github.com/4379711/amz-sdk@v1.5.0
```

## Amazon Ads

| Previous entry point | Current entry point |
| --- | --- |
| Ads Reporting v3 and Sponsored Brands v2 reports | `advertising/report_v1` uses `ReportsAPI.CreateReport`, `RetrieveReport`, and `DeleteReport`. [Official API reference](https://advertising.amazon.com/API/docs/en-us/api-spec-v1-reports) |
| Marketing Stream v1 | `advertising/ams_v2` uses `StreamSubscriptionsAPI` to create, query, retrieve, and delete subscriptions. [Official API reference](https://advertising.amazon.com/API/docs/en-us/api-spec-v1-streamsubscriptions) |
| Sponsored Display snapshots | `advertising/exports` requests campaign, ad group, target, and ad exports. Pass the export entity type to `GetExport` and download the file from the signed URL in the completed response. [Official export guide](https://advertising.amazon.com/API/docs/en-us/guides/exports/get-started) |
| Sponsored Display v2 reports | Use `advertising/report_v1` with the Sponsored Display dimensions and metrics for the performance data you need. [Official reporting guide](https://advertising.amazon.com/API/docs/en-us/guides/reporting/ads-v1/quickstart) |
| Sponsored Brands Product Collection and Product Collection Extended | Use `adsClient.AdsAPI.CreateSponsoredBrandsManualCollectionAds` or `CreateSponsoredBrandsAutoCollectionAds` in `advertising/sb_v4`. Use the corresponding `UpdateSponsoredBrandsManualCollectionAds` or `UpdateSponsoredBrandsAutoCollectionAds` on `AdCreativesAPI`. [Official collection migration guide](https://advertising.amazon.com/API/docs/en-us/reference/migration-guides/sb-product-collection) |

Unified Reporting sends advertiser or manager account identifiers in `accessRequestedAccounts` when creating reports. Provide dimensions and metrics in each report's `query.fields`, and inspect the per-item results on an HTTP 207 response. A completed report can return multiple download parts. Standardized conversion metrics use the traffic date for attribution. [Unified Reporting quickstart](https://advertising.amazon.com/API/docs/en-us/guides/reporting/ads-v1/quickstart)

If you have a Sponsored Ads profile ID, query advertiser accounts and match it against `alternateIds[].profileId`. Use the matching Global Account's `advertiserAccountId` in `accessRequestedAccounts` for your Sponsored Ads reports or Stream v2 subscriptions. [QueryAdvertiserAccount guide](https://advertising.amazon.com/API/docs/en-us/guides/account-management/query-advertiser-accounts)

Marketing Stream v2 subscriptions write Parquet files to S3 and send file notifications to SQS. The files contain totals per time window. Apply the highest batch version for each record. Move v1 entity-state and budget-consumption messages to the relevant Campaign Management APIs and recommendation messages to the Recommendations API. [Stream migration guide](https://advertising.amazon.com/API/docs/en-us/guides/amazon-marketing-stream/v2/migrate-from-v1) · [Ads deprecation schedule](https://advertising.amazon.com/API/docs/en-us/release-notes/deprecations)

Remove the old Sponsored Brands bidding fields `BidAdjustmentsByShopperSegment` and `BidOptimizationStrategy` from callers. For Sponsored Products budget recommendations, use `SpecialEvent.DailyBudget` in place of the deprecated multiplier. Theme-based bid recommendations use the v4 media type. [Ads release notes](https://advertising.amazon.com/API/docs/en-us/release-notes/index)

## Selling Partner API

- Replace the six legacy Orders v0 read operations with `orders_20260101.OrdersAPI.SearchOrders` and `GetOrder`. Request optional data using `IncludedData`. Use Orders v0 for shipment confirmation, shipment status updates, and regulated-order operations. [Orders migration guide](https://developer-docs.amazon/sp-api/docs/orders-api-migration-guide)
- Replace the three Finances v0 event queries with `finances_20240619.DefaultAPI.ListTransactions`. Set `RelatedIdentifierName` to `ORDER_ID` or `FINANCIAL_EVENT_GROUP_ID` and set `RelatedIdentifierValue` for a lookup by ID. The same package exposes `ListBalances` and `ListSummary`. [Finances API reference](https://developer-docs.amazon/sp-api/reference/listtransactions)
- Use `fulfillment_outbound_20260704.FulfillmentOutboundAPI` for the current MCF order lifecycle, and handle both accepted and completed outcomes from `CreateOrder`. Use `GetOrderPreview` to check fulfillability for known SKUs. The SDK removed the deprecated `GetFeatureInventory`, `GetFeatureSKU`, `GetFeatures`, `CreateFulfillmentReturn`, and `ListReturnReasonCodes`. The new version offers no direct equivalent for feature inventory enumeration or returns. Use `tracking_20260130.TrackingAPI` for shipments supported by the new Tracking API. [Fulfillment Outbound migration guide](https://developer-docs.amazon/sp-api/docs/fulfillment-outbound-migration-guide)
- Drop the `MarketplaceId` setter from calls to `fulfillment_inbound_v0.GetShipmentItemsByShipmentId`. The SDK removed `PackingOption.SupportedShippingConfigurations` and its dedicated type. Read shipping requirements from `PackingOption.SupportedConfigurations[].ShippingRequirements`. [Inbound item reference](https://developer-docs.amazon/sp-api/reference/getshipmentitemsbyshipmentid) · [Packing options reference](https://developer-docs.amazon/sp-api/reference/listpackingoptions)

# Upgrading to v1.4.0

```bash
go get github.com/4379711/amz-sdk@v1.4.0
```

`sp_v3` `KeywordTargetsAPI.GetRankedKeywordRecommendation` uses version 5 of the
ranked keyword recommendations contract (`application/vnd.spkeywordsrecommendation.v5+json`).
Amazon answers the version 3 media type with a JSON array, which earlier releases
decoded as a single `KeywordTargetResponse`, so `Execute()` returned a type-mismatch error.

| API | Earlier | From v1.4.0 |
| --- | --- | --- |
| `ApiGetRankedKeywordRecommendationRequest.GetRankedKeywordRecommendationRequest` | `GetRankedKeywordRecommendationRequest` | `GetRankedKeywordRecommendationRequest1` |
| `ApiGetRankedKeywordRecommendationRequest.Execute` | `*KeywordTargetResponse` | `*RankedTargetWithThemedBidsResponse` |

Build the request body with `RankedKeywordTargetsForAsinsRequestAsGetRankedKeywordRecommendationRequest1`
or `RankedKeywordTargetsForAdGroupRequestAsGetRankedKeywordRecommendationRequest1`:

```go
req := sp_v3.RankedKeywordTargetsForAsinsRequest{Asins: asins, RecommendationType: "KEYWORDS_FOR_ASINS"}
res, _, err := client.KeywordTargetsAPI.GetRankedKeywordRecommendation(ctx).
    GetRankedKeywordRecommendationRequest(sp_v3.RankedKeywordTargetsForAsinsRequestAsGetRankedKeywordRecommendationRequest1(&req)).
    Execute()
```

Each keyword carries one `bidInfo` entry per match type and theme. `bid` and the
`suggestedBid` range are in minor currency units (for example cents). The suggested
bid is `suggestedBid.rangeMedian`, exposed as `BidValues.RangeMedian`; this endpoint
does not populate `suggested`. `impactMetrics` can be null.

Version 5 is available in US, CA, BR, MX, UK, DE, FR, ES, IN, IT, NL, AE, SA, TR,
EG, BE, SE, PL, JP, AU and SG.

# Upgrading to v1.3.0

The Go module path remains `github.com/4379711/amz-sdk`. Existing v1 import paths
can be retained:

```bash
go get github.com/4379711/amz-sdk@v1.3.0
```

```go
import (
    "github.com/4379711/amz-sdk/advertising/sp_v3"
    "github.com/4379711/amz-sdk/pkg"
)
```

Applications whose campaign IDs are strings can keep those fields as strings.
This release retains the module path but includes the source-incompatible
generated-type corrections listed below. Consumers of those APIs must update the
affected arguments and fields; keeping the import path does not remove those
type changes.

For local SDK integration tests, use one dependency and replacement:

```go
require github.com/4379711/amz-sdk v1.3.0

replace github.com/4379711/amz-sdk => ../
```

# Numeric entity IDs

Numeric Amazon entity IDs use `int64` in the Go API and JSON numbers on the wire.
The following public types require callers that use `float32` variables or pointers
to update those declarations. Existing string IDs retain their string types.

| Package | Affected API or model | ID fields |
| --- | --- | --- |
| `advertising/sp_v3` | CreateAssociatedBudgetRulesForSPCampaigns, DisassociateAssociatedBudgetRuleForSPCampaigns, ListAssociatedBudgetRulesForSPCampaigns | campaignId parameter and request field |
| `advertising/sb_v4` | CreateAssociatedBudgetRulesForSBCampaigns, DisassociateAssociatedBudgetRuleForSBCampaigns, ListAssociatedBudgetRulesForSBCampaigns | campaignId parameter and request field |
| `advertising/sd_v1` | CampaignResponseEx | CampaignId |
| `advertising/sd_v1` | AdGroupResponseEx | CampaignId, AdGroupId |
| `advertising/sd_v1` | ProductAdResponse | AdId |
| `advertising/sd_v1` | ProductAdResponseEx | CampaignId, AdGroupId, AdId |
| `advertising/sd_v1` | TargetingClauseEx | CampaignId, AdGroupId, TargetId |
| `advertising/sd_v1` | NegativeTargetingClauseEx | AdGroupId, TargetId |
| `advertising/sd_v1` | CreateCreative | AdGroupId |
| `advertising/sd_v1` | Creative, CreativeUpdate, CreativeResponse, CreativeModeration | CreativeId |

Constructors, getters, `Get…Ok` methods and setters use the matching `int64` or
`*int64` type. JSON property names and optional-field behavior are preserved.
Prices, bids, budgets and existing string identifiers are outside this mapping.

```go
campaignID := int64(36027908138365)
request := client.BudgetRulesAPI.ListAssociatedBudgetRulesForSPCampaigns(ctx, campaignID)
```

When an application stores an ID as a string, convert only at an API boundary that
requires an integer:

```go
campaignID, err := strconv.ParseInt(rawID, 10, 64)
if err != nil {
    return err
}
```

Converting an ID that has already been rounded through `float32` cannot recover
the original value. Obtain it from the original string or Amazon response.

These are source-incompatible public Go type corrections included in v1.3.0.
The `pkg.IAuth` interface, authentication hooks and SP campaign string IDs retain
their existing public signatures.

# SD targeting expressions

`GetActualInstance()` selects a nested predicate for an array `value`, a legacy
predicate when `eventType` is present, a content predicate for
`contentCategorySameAs`, and a regular predicate for other scalar types. Callers
that type-assert the result should handle the selected type rather than assuming
every scalar expression is a content predicate.

`TargetingPredicateBase` and `SDTargetingPredicateBaseV31` carry private JSON state
to keep extension fields attached when nested elements are copied or reordered.
Use their constructors or keyed struct literals rather than positional literals.
Setting more than one variant in either targeting union returns a marshal error.

Edits to known fields are reflected in outgoing JSON. Unknown fields remain with
the parsed object; replacing an element with a newly constructed object uses the
new object's fields. Setting an optional field from a non-nil value to nil removes
that field. Assigning nil to a field already decoded from null preserves null,
because it is indistinguishable from leaving the field untouched.

# TLS and authentication

Both SDK HTTP transports verify server certificates by default. Applications
using a private certificate authority can set `TLSClientConfig.RootCAs` before
making requests. Report download clients that reuse `LongTimeHttpClient.Transport`
also use this verification.

Requests waiting for token refresh honor their own context cancellation. The
shared refresh has an independent 180-second limit and can complete for other
waiters or populate the cache after one waiter cancels.

Pass the original callback URL to `RedirectURL`; `GetLwaURL` performs query
encoding. Do not pre-encode the URL before assigning it.

# Enum decoding and exception codes

String enums preserve unknown response values. Use `IsValid()` or the corresponding
`New…FromValue()` constructor for explicit checks against the known values.
Non-string JSON values, except null, still produce decoding errors.

The following exported `sp_v3` exception-code constants use uppercase values from
v1.3.0. Code comparing stored earlier values against these constants should account for the
value changes. Decoding preserves the incoming spelling; it does not normalize it.

| Exception code | Earlier value | Value from v1.3.0 |
| --- | --- | --- |
| AccessDenied | `accessDenied` | `ACCESS_DENIED` |
| InternalServerException | `internalServerException` | `INTERNAL_SERVER_EXCEPTION` |
| NotImplemented | `notImplemented` | `NOT_IMPLEMENTED` |
| SchemaValidation | `invalidSchema` | `INVALID_SCHEMA` |
| ServiceUnavailable | `serviceUnavailable` | `SERVICE_UNAVAILABLE` |
| Throttling | `throttled` | `THROTTLED` |
| Unauthenticated | `unauthenticated` | `UNAUTHENTICATED` |
