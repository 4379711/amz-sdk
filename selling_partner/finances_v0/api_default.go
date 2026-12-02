package finances_v0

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

type ApiListFinancialEventGroupsRequest struct {
	ctx                              context.Context
	ApiService                       *DefaultAPIService
	maxResultsPerPage                *int32
	financialEventGroupStartedBefore *time.Time
	financialEventGroupStartedAfter  *time.Time
	nextToken                        *string
}

// The maximum number of results to return per page. If the response exceeds the maximum number of transactions or 10 MB, the API responds with &#39;InvalidInput&#39;.
func (r ApiListFinancialEventGroupsRequest) MaxResultsPerPage(maxResultsPerPage int32) ApiListFinancialEventGroupsRequest {
	r.maxResultsPerPage = &maxResultsPerPage
	return r
}

// A date used for selecting financial event groups that opened before (but not at) a specified date and time, in [ISO 8601](https://developer-docs.amazon.com/sp-api/docs/iso-8601) format. The date-time  must be later than FinancialEventGroupStartedAfter and no later than two minutes before the request was submitted. If FinancialEventGroupStartedAfter and FinancialEventGroupStartedBefore are more than 180 days apart, no financial event groups are returned.
func (r ApiListFinancialEventGroupsRequest) FinancialEventGroupStartedBefore(financialEventGroupStartedBefore time.Time) ApiListFinancialEventGroupsRequest {
	r.financialEventGroupStartedBefore = &financialEventGroupStartedBefore
	return r
}

// A date used for selecting financial event groups that opened after (or at) a specified date and time, in [ISO 8601](https://developer-docs.amazon.com/sp-api/docs/iso-8601) format. The date-time must be no later than two minutes before the request was submitted.
func (r ApiListFinancialEventGroupsRequest) FinancialEventGroupStartedAfter(financialEventGroupStartedAfter time.Time) ApiListFinancialEventGroupsRequest {
	r.financialEventGroupStartedAfter = &financialEventGroupStartedAfter
	return r
}

// A string token returned in the response of your previous request.
func (r ApiListFinancialEventGroupsRequest) NextToken(nextToken string) ApiListFinancialEventGroupsRequest {
	r.nextToken = &nextToken
	return r
}

func (r ApiListFinancialEventGroupsRequest) Execute() (*ListFinancialEventGroupsResponse, *http.Response, error) {
	return r.ApiService.ListFinancialEventGroupsExecute(r)
}

/*
ListFinancialEventGroups Method for ListFinancialEventGroups

Returns financial event groups for a given date range. It may take up to 48 hours for orders to appear in your financial events.

**Usage Plan:**

| Rate (requests per second) | Burst |
| ---- | ---- |
| 0.5 | 30 |

The `x-amzn-RateLimit-Limit` response header returns the usage plan rate limits that were applied to the requested operation, when available. The table above indicates the default rate and burst values for this operation. Selling partners whose business demands require higher throughput may see higher rate and burst values than those shown here. For more information, see [Usage Plans and Rate Limits in the Selling Partner API](https://developer-docs.amazon.com/sp-api/docs/usage-plans-and-rate-limits-in-the-sp-api).

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiListFinancialEventGroupsRequest
*/
func (a *DefaultAPIService) ListFinancialEventGroups(ctx context.Context) ApiListFinancialEventGroupsRequest {
	return ApiListFinancialEventGroupsRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return ListFinancialEventGroupsResponse
func (a *DefaultAPIService) ListFinancialEventGroupsExecute(r ApiListFinancialEventGroupsRequest) (*ListFinancialEventGroupsResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    interface{}
		formFiles           []formFile
		localVarReturnValue *ListFinancialEventGroupsResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "DefaultAPIService.ListFinancialEventGroups")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/finances/v0/financialEventGroups"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	if r.maxResultsPerPage != nil {
		parameterAddToHeaderOrQuery(localVarQueryParams, "MaxResultsPerPage", r.maxResultsPerPage, "", "")
	}
	if r.financialEventGroupStartedBefore != nil {
		parameterAddToHeaderOrQuery(localVarQueryParams, "FinancialEventGroupStartedBefore", r.financialEventGroupStartedBefore, "", "")
	}
	if r.financialEventGroupStartedAfter != nil {
		parameterAddToHeaderOrQuery(localVarQueryParams, "FinancialEventGroupStartedAfter", r.financialEventGroupStartedAfter, "", "")
	}
	if r.nextToken != nil {
		parameterAddToHeaderOrQuery(localVarQueryParams, "NextToken", r.nextToken, "", "")
	}
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, formFiles)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 400 {
		err = &GenericOpenAPIError{
			body:  localVarBody,
			error: localVarHTTPResponse.Status,
		}
	} else {
		err = a.client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	}
	return localVarReturnValue, localVarHTTPResponse, err
}
