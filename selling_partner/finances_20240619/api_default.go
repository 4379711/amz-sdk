package finances_20240619

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
	"time"
)

// DefaultAPIService DefaultAPI service
type DefaultAPIService service

type ApiListTransactionsRequest struct {
	ctx                    context.Context
	ApiService             *DefaultAPIService
	postedAfter            *time.Time
	postedBefore           *time.Time
	marketplaceId          *string
	transactionStatus      *string
	relatedIdentifierName  *string
	relatedIdentifierValue *string
	nextToken              *string
}

// PostedAfter filters by the earliest posting time. It is required unless a related identifier is supplied.
func (r ApiListTransactionsRequest) PostedAfter(postedAfter time.Time) ApiListTransactionsRequest {
	r.postedAfter = &postedAfter
	return r
}

// PostedBefore filters by the exclusive upper posting time. The default is two minutes before the request.
func (r ApiListTransactionsRequest) PostedBefore(postedBefore time.Time) ApiListTransactionsRequest {
	r.postedBefore = &postedBefore
	return r
}

// MarketplaceId filters by marketplace. Omit it to retrieve US merchant-fulfilled orders.
func (r ApiListTransactionsRequest) MarketplaceId(marketplaceId string) ApiListTransactionsRequest {
	r.marketplaceId = &marketplaceId
	return r
}

// TransactionStatus filters by DEFERRED, RELEASED, or DEFERRED_RELEASED.
func (r ApiListTransactionsRequest) TransactionStatus(transactionStatus string) ApiListTransactionsRequest {
	r.transactionStatus = &transactionStatus
	return r
}

// RelatedIdentifierName selects FINANCIAL_EVENT_GROUP_ID, ORDER_ID, or SETTLEMENT_ID.
func (r ApiListTransactionsRequest) RelatedIdentifierName(relatedIdentifierName string) ApiListTransactionsRequest {
	r.relatedIdentifierName = &relatedIdentifierName
	return r
}

// RelatedIdentifierValue sets the value of the selected identifier.
func (r ApiListTransactionsRequest) RelatedIdentifierValue(relatedIdentifierValue string) ApiListTransactionsRequest {
	r.relatedIdentifierValue = &relatedIdentifierValue
	return r
}

// A string token returned in the response of your previous request.
func (r ApiListTransactionsRequest) NextToken(nextToken string) ApiListTransactionsRequest {
	r.nextToken = &nextToken
	return r
}

func (r ApiListTransactionsRequest) Execute() (*ListTransactionsResponseWrapper, *http.Response, error) {
	return r.ApiService.ListTransactionsExecute(r)
}

/*
ListTransactions Method for ListTransactions

Returns transactions for the given parameters. It may take up to 48 hours for transactions to appear in your transaction events.

**Usage Plan:**

| Rate (requests per second) | Burst |
| ---- | ---- |
| 0.5 | 10 |

The `x-amzn-RateLimit-Limit` response header returns the usage plan rate limits that were applied to the requested operation, when available. The table above indicates the default rate and burst values for this operation. Selling partners whose business demands require higher throughput may see higher rate and burst values than those shown here. For more information, see [Usage Plans and Rate Limits in the Selling Partner API](https://developer-docs.amazon.com/sp-api/docs/usage-plans-and-rate-limits-in-the-sp-api).

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiListTransactionsRequest
*/
func (a *DefaultAPIService) ListTransactions(ctx context.Context) ApiListTransactionsRequest {
	return ApiListTransactionsRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return ListTransactionsResponse
func (a *DefaultAPIService) ListTransactionsExecute(r ApiListTransactionsRequest) (*ListTransactionsResponseWrapper, *http.Response, error) {
	if (r.relatedIdentifierName == nil) != (r.relatedIdentifierValue == nil) {
		return nil, nil, reportError("relatedIdentifierName and relatedIdentifierValue must be specified together")
	}
	if r.postedAfter == nil && r.relatedIdentifierName == nil {
		return nil, nil, reportError("postedAfter is required when no related identifier is specified")
	}

	query := url.Values{}
	if r.postedAfter != nil {
		parameterAddToHeaderOrQuery(query, "postedAfter", r.postedAfter, "", "")
	}
	if r.postedBefore != nil {
		parameterAddToHeaderOrQuery(query, "postedBefore", r.postedBefore, "", "")
	}
	if r.marketplaceId != nil {
		query.Set("marketplaceId", *r.marketplaceId)
	}
	if r.transactionStatus != nil {
		query.Set("transactionStatus", *r.transactionStatus)
	}
	if r.relatedIdentifierName != nil {
		query.Set("relatedIdentifierName", *r.relatedIdentifierName)
		query.Set("relatedIdentifierValue", *r.relatedIdentifierValue)
	}
	if r.nextToken != nil {
		query.Set("nextToken", *r.nextToken)
	}

	return executeFinancesList[ListTransactionsResponseWrapper](a.client, r.ctx, "ListTransactions", "transactions", query)
}

type ApiListBalancesRequest struct {
	ctx            context.Context
	ApiService     *DefaultAPIService
	marketplaceIds *[]string
	balanceType    *string
	accountType    *string
	asOfDate       *string
	nextToken      *string
}

// MarketplaceIds limits balances to the selected marketplaces.
func (r ApiListBalancesRequest) MarketplaceIds(marketplaceIds []string) ApiListBalancesRequest {
	r.marketplaceIds = &marketplaceIds
	return r
}

// BalanceType limits results to the selected balance type.
func (r ApiListBalancesRequest) BalanceType(balanceType string) ApiListBalancesRequest {
	r.balanceType = &balanceType
	return r
}

// AccountType limits results to the selected account type.
func (r ApiListBalancesRequest) AccountType(accountType string) ApiListBalancesRequest {
	r.accountType = &accountType
	return r
}

// AsOfDate requests a historical balance for a date in YYYY-MM-DD format.
func (r ApiListBalancesRequest) AsOfDate(asOfDate string) ApiListBalancesRequest {
	r.asOfDate = &asOfDate
	return r
}

// NextToken retrieves the next page with the same filters as the previous page.
func (r ApiListBalancesRequest) NextToken(nextToken string) ApiListBalancesRequest {
	r.nextToken = &nextToken
	return r
}

func (r ApiListBalancesRequest) Execute() (*ListBalancesResponse, *http.Response, error) {
	return r.ApiService.ListBalancesExecute(r)
}

// ListBalances retrieves current or historical balances by account and marketplace.
func (a *DefaultAPIService) ListBalances(ctx context.Context) ApiListBalancesRequest {
	return ApiListBalancesRequest{ApiService: a, ctx: ctx}
}

func (a *DefaultAPIService) ListBalancesExecute(r ApiListBalancesRequest) (*ListBalancesResponse, *http.Response, error) {
	query := url.Values{}
	if r.marketplaceIds != nil {
		parameterAddToHeaderOrQuery(query, "marketplaceIds", r.marketplaceIds, "form", "csv")
	}
	if r.balanceType != nil {
		query.Set("balanceType", *r.balanceType)
	}
	if r.accountType != nil {
		query.Set("accountType", *r.accountType)
	}
	if r.asOfDate != nil {
		query.Set("asOfDate", *r.asOfDate)
	}
	if r.nextToken != nil {
		query.Set("nextToken", *r.nextToken)
	}
	return executeFinancesList[ListBalancesResponse](a.client, r.ctx, "ListBalances", "balances", query)
}

type ApiListSummaryRequest struct {
	ctx                    context.Context
	ApiService             *DefaultAPIService
	marketplaceIds         *[]string
	accountType            *string
	relatedIdentifierName  *string
	relatedIdentifierValue *string
	periodStart            *string
	periodEnd              *string
	nextToken              *string
}

// MarketplaceIds limits summaries to the selected marketplaces.
func (r ApiListSummaryRequest) MarketplaceIds(marketplaceIds []string) ApiListSummaryRequest {
	r.marketplaceIds = &marketplaceIds
	return r
}

// AccountType limits results to the selected account type.
func (r ApiListSummaryRequest) AccountType(accountType string) ApiListSummaryRequest {
	r.accountType = &accountType
	return r
}

// RelatedIdentifierName selects the settlement identifier type, SETTLEMENT_ID.
func (r ApiListSummaryRequest) RelatedIdentifierName(relatedIdentifierName string) ApiListSummaryRequest {
	r.relatedIdentifierName = &relatedIdentifierName
	return r
}

// RelatedIdentifierValue sets the settlement ID to look up.
func (r ApiListSummaryRequest) RelatedIdentifierValue(relatedIdentifierValue string) ApiListSummaryRequest {
	r.relatedIdentifierValue = &relatedIdentifierValue
	return r
}

// PeriodStart sets the inclusive start date in YYYY-MM-DD format.
func (r ApiListSummaryRequest) PeriodStart(periodStart string) ApiListSummaryRequest {
	r.periodStart = &periodStart
	return r
}

// PeriodEnd sets the inclusive end date in YYYY-MM-DD format.
func (r ApiListSummaryRequest) PeriodEnd(periodEnd string) ApiListSummaryRequest {
	r.periodEnd = &periodEnd
	return r
}

// NextToken retrieves the next page with the same filters as the previous page.
func (r ApiListSummaryRequest) NextToken(nextToken string) ApiListSummaryRequest {
	r.nextToken = &nextToken
	return r
}

func (r ApiListSummaryRequest) Execute() (*SummaryResponse, *http.Response, error) {
	return r.ApiService.ListSummaryExecute(r)
}

// ListSummary retrieves financial summaries by date range or settlement ID.
func (a *DefaultAPIService) ListSummary(ctx context.Context) ApiListSummaryRequest {
	return ApiListSummaryRequest{ApiService: a, ctx: ctx}
}

func (a *DefaultAPIService) ListSummaryExecute(r ApiListSummaryRequest) (*SummaryResponse, *http.Response, error) {
	query := url.Values{}
	if r.marketplaceIds != nil {
		parameterAddToHeaderOrQuery(query, "marketplaceIds", r.marketplaceIds, "form", "csv")
	}
	if r.accountType != nil {
		query.Set("accountType", *r.accountType)
	}
	if r.relatedIdentifierName != nil {
		query.Set("relatedIdentifierName", *r.relatedIdentifierName)
	}
	if r.relatedIdentifierValue != nil {
		query.Set("relatedIdentifierValue", *r.relatedIdentifierValue)
	}
	if r.periodStart != nil {
		query.Set("periodStart", *r.periodStart)
	}
	if r.periodEnd != nil {
		query.Set("periodEnd", *r.periodEnd)
	}
	if r.nextToken != nil {
		query.Set("nextToken", *r.nextToken)
	}
	return executeFinancesList[SummaryResponse](a.client, r.ctx, "ListSummary", "summary", query)
}

func executeFinancesList[T any](client *APIClient, ctx context.Context, operation string, resource string, query url.Values) (*T, *http.Response, error) {
	basePath, err := client.cfg.ServerURLWithContext(ctx, "DefaultAPIService."+operation)
	if err != nil {
		return nil, nil, &GenericOpenAPIError{error: err.Error()}
	}

	headers := map[string]string{"Accept": "application/json"}
	path := basePath + "/finances/2024-06-19/" + resource
	request, err := client.prepareRequest(ctx, path, http.MethodGet, nil, headers, query, nil, nil)
	if err != nil {
		return nil, nil, err
	}

	response, err := client.callAPI(request)
	if err != nil || response == nil {
		return nil, response, err
	}

	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	response.Body = io.NopCloser(bytes.NewReader(body))
	if err != nil {
		return nil, response, err
	}

	if response.StatusCode >= 400 {
		apiError := &GenericOpenAPIError{body: body, error: response.Status}
		var errorList ErrorList
		if client.decode(&errorList, body, response.Header.Get("Content-Type")) == nil && len(errorList.Errors) > 0 {
			apiError.model = errorList
		}
		return nil, response, apiError
	}

	var result *T
	err = client.decode(&result, body, response.Header.Get("Content-Type"))
	return result, response, err
}
