package fulfillment_outbound_20200701

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/4379711/amz-sdk/selling_partner/internal/spapi"
)

// FbaOutboundAPIService FbaOutboundAPI service
type FbaOutboundAPIService service

type ApiCancelFulfillmentOrderRequest struct {
	ctx                      context.Context
	ApiService               *FbaOutboundAPIService
	sellerFulfillmentOrderId string
}

func (r ApiCancelFulfillmentOrderRequest) Execute() (*CancelFulfillmentOrderResponse, *http.Response, error) {
	return r.ApiService.CancelFulfillmentOrderExecute(r)
}

/*
CancelFulfillmentOrder Method for CancelFulfillmentOrder

Requests that Amazon stop attempting to fulfill the fulfillment order indicated by the specified order identifier.

**Usage Plan:**

| Rate (requests per second) | Burst |
| ---- | ---- |
| 2 | 30 |

The `x-amzn-RateLimit-Limit` response header returns the usage plan rate limits that were applied to the requested operation, when available. The table above indicates the default rate and burst values for this operation. Selling partners whose business demands require higher throughput may have higher rate and burst values than those shown here. For more information, refer to [Usage Plans and Rate Limits in the Selling Partner API](https://developer-docs.amazon.com/sp-api/docs/usage-plans-and-rate-limits-in-the-sp-api).

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param sellerFulfillmentOrderId The identifier assigned to the item by the seller when the fulfillment order was created.
	@return ApiCancelFulfillmentOrderRequest
*/
func (a *FbaOutboundAPIService) CancelFulfillmentOrder(ctx context.Context, sellerFulfillmentOrderId string) ApiCancelFulfillmentOrderRequest {
	return ApiCancelFulfillmentOrderRequest{
		ApiService:               a,
		ctx:                      ctx,
		sellerFulfillmentOrderId: sellerFulfillmentOrderId,
	}
}

// Execute executes the request
//
//	@return CancelFulfillmentOrderResponse
func (a *FbaOutboundAPIService) CancelFulfillmentOrderExecute(r ApiCancelFulfillmentOrderRequest) (*CancelFulfillmentOrderResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodPut
		localVarPostBody    interface{}
		formFiles           []formFile
		localVarReturnValue *CancelFulfillmentOrderResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "FbaOutboundAPIService.CancelFulfillmentOrder")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/fba/outbound/2020-07-01/fulfillmentOrders/{sellerFulfillmentOrderId}/cancel"
	localVarPath = strings.Replace(localVarPath, "{"+"sellerFulfillmentOrderId"+"}", url.PathEscape(parameterValueToString(r.sellerFulfillmentOrderId, "sellerFulfillmentOrderId")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if strlen(r.sellerFulfillmentOrderId) > 40 {
		return localVarReturnValue, nil, reportError("sellerFulfillmentOrderId must have less than 40 elements")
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

type ApiCreateFulfillmentOrderRequest struct {
	ctx        context.Context
	ApiService *FbaOutboundAPIService
	body       *CreateFulfillmentOrderRequest
}

// CreateFulfillmentOrderRequest parameter
func (r ApiCreateFulfillmentOrderRequest) Body(body CreateFulfillmentOrderRequest) ApiCreateFulfillmentOrderRequest {
	r.body = &body
	return r
}

func (r ApiCreateFulfillmentOrderRequest) Execute() (*CreateFulfillmentOrderResponse, *http.Response, error) {
	return r.ApiService.CreateFulfillmentOrderExecute(r)
}

/*
CreateFulfillmentOrder Method for CreateFulfillmentOrder

Requests that Amazon ship items from the seller's inventory in Amazon's fulfillment network to a destination address.

**Usage Plan:**

| Rate (requests per second) | Burst |
| ---- | ---- |
| 2 | 30 |

The `x-amzn-RateLimit-Limit` response header returns the usage plan rate limits that were applied to the requested operation, when available. The table above indicates the default rate and burst values for this operation. Selling partners whose business demands require higher throughput may have higher rate and burst values than those shown here. For more information, refer to [Usage Plans and Rate Limits in the Selling Partner API](https://developer-docs.amazon.com/sp-api/docs/usage-plans-and-rate-limits-in-the-sp-api)

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiCreateFulfillmentOrderRequest
*/
func (a *FbaOutboundAPIService) CreateFulfillmentOrder(ctx context.Context) ApiCreateFulfillmentOrderRequest {
	return ApiCreateFulfillmentOrderRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return CreateFulfillmentOrderResponse
func (a *FbaOutboundAPIService) CreateFulfillmentOrderExecute(r ApiCreateFulfillmentOrderRequest) (*CreateFulfillmentOrderResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodPost
		localVarPostBody    interface{}
		formFiles           []formFile
		localVarReturnValue *CreateFulfillmentOrderResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "FbaOutboundAPIService.CreateFulfillmentOrder")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/fba/outbound/2020-07-01/fulfillmentOrders"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.body == nil {
		return localVarReturnValue, nil, reportError("body is required and must be specified")
	}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/json"}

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
	// body params
	localVarPostBody = r.body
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

type ApiDeliveryOffersRequest struct {
	ctx        context.Context
	ApiService *FbaOutboundAPIService
	body       *GetDeliveryOffersRequest
}

// GetDeliveryOffersRequest parameter
func (r ApiDeliveryOffersRequest) Body(body GetDeliveryOffersRequest) ApiDeliveryOffersRequest {
	r.body = &body
	return r
}

func (r ApiDeliveryOffersRequest) Execute() (*GetDeliveryOffersResponse, *http.Response, error) {
	return r.ApiService.DeliveryOffersExecute(r)
}

/*
DeliveryOffers Method for DeliveryOffers

Returns delivery options that include an estimated delivery date and offer expiration, based on criteria that you specify.

**Usage Plan:**

| Rate (requests per second) | Burst |
| ---- | ---- |
| 5 | 30 |

The `x-amzn-RateLimit-Limit` response header returns the usage plan rate limits that were applied to the requested operation, when available. The table above indicates the default rate and burst values for this operation. Selling partners whose business demands require higher throughput may have higher rate and burst values than those shown here. For more information, refer to [Usage Plans and Rate Limits in the Selling Partner API](https://developer-docs.amazon.com/sp-api/docs/usage-plans-and-rate-limits-in-the-sp-api).

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiDeliveryOffersRequest
*/
func (a *FbaOutboundAPIService) DeliveryOffers(ctx context.Context) ApiDeliveryOffersRequest {
	return ApiDeliveryOffersRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return GetDeliveryOffersResponse
func (a *FbaOutboundAPIService) DeliveryOffersExecute(r ApiDeliveryOffersRequest) (*GetDeliveryOffersResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodPost
		localVarPostBody    interface{}
		formFiles           []formFile
		localVarReturnValue *GetDeliveryOffersResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "FbaOutboundAPIService.DeliveryOffers")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/fba/outbound/2020-07-01/deliveryOffers"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.body == nil {
		return localVarReturnValue, nil, reportError("body is required and must be specified")
	}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/json"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json", "payload"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	// body params
	localVarPostBody = r.body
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

type ApiGetFulfillmentOrderRequest struct {
	ctx                      context.Context
	ApiService               *FbaOutboundAPIService
	sellerFulfillmentOrderId string
}

func (r ApiGetFulfillmentOrderRequest) Execute() (*GetFulfillmentOrderResponse, *http.Response, error) {
	return r.ApiService.GetFulfillmentOrderExecute(r)
}

/*
GetFulfillmentOrder Method for GetFulfillmentOrder

Returns the fulfillment order indicated by the specified order identifier.

**Usage Plan:**

| Rate (requests per second) | Burst |
| ---- | ---- |
| 2 | 30 |

The `x-amzn-RateLimit-Limit` response header returns the usage plan rate limits that were applied to the requested operation, when available. The table above indicates the default rate and burst values for this operation. Selling partners whose business demands require higher throughput may have higher rate and burst values than those shown here. For more information, refer to [Usage Plans and Rate Limits in the Selling Partner API](https://developer-docs.amazon.com/sp-api/docs/usage-plans-and-rate-limits-in-the-sp-api).

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param sellerFulfillmentOrderId The identifier assigned to the item by the seller when the fulfillment order was created.
	@return ApiGetFulfillmentOrderRequest
*/
func (a *FbaOutboundAPIService) GetFulfillmentOrder(ctx context.Context, sellerFulfillmentOrderId string) ApiGetFulfillmentOrderRequest {
	return ApiGetFulfillmentOrderRequest{
		ApiService:               a,
		ctx:                      ctx,
		sellerFulfillmentOrderId: sellerFulfillmentOrderId,
	}
}

// Execute executes the request
//
//	@return GetFulfillmentOrderResponse
func (a *FbaOutboundAPIService) GetFulfillmentOrderExecute(r ApiGetFulfillmentOrderRequest) (*GetFulfillmentOrderResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    interface{}
		formFiles           []formFile
		localVarReturnValue *GetFulfillmentOrderResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "FbaOutboundAPIService.GetFulfillmentOrder")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/fba/outbound/2020-07-01/fulfillmentOrders/{sellerFulfillmentOrderId}"
	localVarPath = strings.Replace(localVarPath, "{"+"sellerFulfillmentOrderId"+"}", url.PathEscape(parameterValueToString(r.sellerFulfillmentOrderId, "sellerFulfillmentOrderId")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if strlen(r.sellerFulfillmentOrderId) > 40 {
		return localVarReturnValue, nil, reportError("sellerFulfillmentOrderId must have less than 40 elements")
	}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json", "payload"}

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

type ApiGetFulfillmentPreviewRequest struct {
	ctx        context.Context
	ApiService *FbaOutboundAPIService
	body       *GetFulfillmentPreviewRequest
}

// GetFulfillmentPreviewRequest parameter
func (r ApiGetFulfillmentPreviewRequest) Body(body GetFulfillmentPreviewRequest) ApiGetFulfillmentPreviewRequest {
	r.body = &body
	return r
}

func (r ApiGetFulfillmentPreviewRequest) Execute() (*GetFulfillmentPreviewResponse, *http.Response, error) {
	return r.ApiService.GetFulfillmentPreviewExecute(r)
}

/*
GetFulfillmentPreview Method for GetFulfillmentPreview

Returns a list of fulfillment order previews based on shipping criteria that you specify.

**Usage Plan:**

| Rate (requests per second) | Burst |
| ---- | ---- |
| 2 | 30 |

The `x-amzn-RateLimit-Limit` response header returns the usage plan rate limits that were applied to the requested operation, when available. The table above indicates the default rate and burst values for this operation. Selling partners whose business demands require higher throughput may have higher rate and burst values than those shown here. For more information, refer to [Usage Plans and Rate Limits in the Selling Partner API](https://developer-docs.amazon.com/sp-api/docs/usage-plans-and-rate-limits-in-the-sp-api).

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiGetFulfillmentPreviewRequest
*/
func (a *FbaOutboundAPIService) GetFulfillmentPreview(ctx context.Context) ApiGetFulfillmentPreviewRequest {
	return ApiGetFulfillmentPreviewRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return GetFulfillmentPreviewResponse
func (a *FbaOutboundAPIService) GetFulfillmentPreviewExecute(r ApiGetFulfillmentPreviewRequest) (*GetFulfillmentPreviewResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodPost
		localVarPostBody    interface{}
		formFiles           []formFile
		localVarReturnValue *GetFulfillmentPreviewResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "FbaOutboundAPIService.GetFulfillmentPreview")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/fba/outbound/2020-07-01/fulfillmentOrders/preview"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.body == nil {
		return localVarReturnValue, nil, reportError("body is required and must be specified")
	}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/json"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json", "payload"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	// body params
	localVarPostBody = r.body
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

type ApiGetPackageTrackingDetailsRequest struct {
	ctx           context.Context
	ApiService    *FbaOutboundAPIService
	packageNumber *int32
}

// The unencrypted package identifier returned by the &#x60;getFulfillmentOrder&#x60; operation.
func (r ApiGetPackageTrackingDetailsRequest) PackageNumber(packageNumber int32) ApiGetPackageTrackingDetailsRequest {
	r.packageNumber = &packageNumber
	return r
}

func (r ApiGetPackageTrackingDetailsRequest) Execute() (*GetPackageTrackingDetailsResponse, *http.Response, error) {
	return r.ApiService.GetPackageTrackingDetailsExecute(r)
}

/*
GetPackageTrackingDetails Method for GetPackageTrackingDetails

Returns delivery tracking information for a package in an outbound shipment for a Multi-Channel Fulfillment order.

**Usage Plan:**

| Rate (requests per second) | Burst |
| ---- | ---- |
| 2 | 30 |

The `x-amzn-RateLimit-Limit` response header returns the usage plan rate limits that were applied to the requested operation, when available. The table above indicates the default rate and burst values for this operation. Selling partners whose business demands require higher throughput may have higher rate and burst values than those shown here. For more information, refer to [Usage Plans and Rate Limits in the Selling Partner API](https://developer-docs.amazon.com/sp-api/docs/usage-plans-and-rate-limits-in-the-sp-api).

For US shipments tracked by a supported tracking identifier, use getShipmentTracking in the Tracking API.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiGetPackageTrackingDetailsRequest
*/
func (a *FbaOutboundAPIService) GetPackageTrackingDetails(ctx context.Context) ApiGetPackageTrackingDetailsRequest {
	return ApiGetPackageTrackingDetailsRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return GetPackageTrackingDetailsResponse
func (a *FbaOutboundAPIService) GetPackageTrackingDetailsExecute(r ApiGetPackageTrackingDetailsRequest) (*GetPackageTrackingDetailsResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    interface{}
		formFiles           []formFile
		localVarReturnValue *GetPackageTrackingDetailsResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "FbaOutboundAPIService.GetPackageTrackingDetails")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/fba/outbound/2020-07-01/tracking"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.packageNumber == nil {
		return localVarReturnValue, nil, reportError("packageNumber is required and must be specified")
	}

	parameterAddToHeaderOrQuery(localVarQueryParams, "packageNumber", r.packageNumber, "", "")
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json", "payload"}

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

type ApiListAllFulfillmentOrdersRequest struct {
	ctx            context.Context
	ApiService     *FbaOutboundAPIService
	queryStartDate *time.Time
	nextToken      *string
}

// A date used to select fulfillment orders that were last updated after (or at) a specified time. An update is defined as any change in fulfillment order status, including the creation of a new fulfillment order.
func (r ApiListAllFulfillmentOrdersRequest) QueryStartDate(queryStartDate time.Time) ApiListAllFulfillmentOrdersRequest {
	r.queryStartDate = &queryStartDate
	return r
}

// A string token returned in the response to your previous request.
func (r ApiListAllFulfillmentOrdersRequest) NextToken(nextToken string) ApiListAllFulfillmentOrdersRequest {
	r.nextToken = &nextToken
	return r
}

func (r ApiListAllFulfillmentOrdersRequest) Execute() (*ListAllFulfillmentOrdersResponse, *http.Response, error) {
	return r.ApiService.ListAllFulfillmentOrdersExecute(r)
}

/*
ListAllFulfillmentOrders Method for ListAllFulfillmentOrders

Returns a list of fulfillment orders fulfilled after (or at) a specified date-time, or indicated by the next token parameter.

**Usage Plan:**

| Rate (requests per second) | Burst |
| ---- | ---- |
| 2 | 30 |

The `x-amzn-RateLimit-Limit` response header returns the usage plan rate limits that were applied to the requested operation, when available. The table above indicates the default rate and burst values for this operation. Selling partners whose business demands require higher throughput may have higher rate and burst values than those shown here. For more information, refer to [Usage Plans and Rate Limits in the Selling Partner API](https://developer-docs.amazon.com/sp-api/docs/usage-plans-and-rate-limits-in-the-sp-api)

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiListAllFulfillmentOrdersRequest
*/
func (a *FbaOutboundAPIService) ListAllFulfillmentOrders(ctx context.Context) ApiListAllFulfillmentOrdersRequest {
	return ApiListAllFulfillmentOrdersRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return ListAllFulfillmentOrdersResponse
func (a *FbaOutboundAPIService) ListAllFulfillmentOrdersExecute(r ApiListAllFulfillmentOrdersRequest) (*ListAllFulfillmentOrdersResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    interface{}
		formFiles           []formFile
		localVarReturnValue *ListAllFulfillmentOrdersResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "FbaOutboundAPIService.ListAllFulfillmentOrders")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/fba/outbound/2020-07-01/fulfillmentOrders"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	if r.queryStartDate != nil {
		parameterAddToHeaderOrQuery(localVarQueryParams, "queryStartDate", r.queryStartDate, "", "")
	}
	if r.nextToken != nil {
		parameterAddToHeaderOrQuery(localVarQueryParams, "nextToken", r.nextToken, "", "")
	}
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json", "payload"}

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

type ApiSubmitFulfillmentOrderStatusUpdateRequest struct {
	ctx                      context.Context
	ApiService               *FbaOutboundAPIService
	body                     *SubmitFulfillmentOrderStatusUpdateRequest
	sellerFulfillmentOrderId string
}

// The identifier assigned to the item by the seller when the fulfillment order was created.
func (r ApiSubmitFulfillmentOrderStatusUpdateRequest) Body(body SubmitFulfillmentOrderStatusUpdateRequest) ApiSubmitFulfillmentOrderStatusUpdateRequest {
	r.body = &body
	return r
}

func (r ApiSubmitFulfillmentOrderStatusUpdateRequest) Execute() (*SubmitFulfillmentOrderStatusUpdateResponse, *http.Response, error) {
	return r.ApiService.SubmitFulfillmentOrderStatusUpdateExecute(r)
}

/*
SubmitFulfillmentOrderStatusUpdate Method for SubmitFulfillmentOrderStatusUpdate

Requests that Amazon update the status of an order in the sandbox testing environment. This is a sandbox-only operation and must be directed to a sandbox endpoint. Refer to [Fulfillment Outbound Dynamic Sandbox Guide](https://developer-docs.amazon.com/sp-api/docs/fulfillment-outbound-dynamic-sandbox-guide) and [Selling Partner API sandbox](https://developer-docs.amazon.com/sp-api/docs/the-selling-partner-api-sandbox) for more information.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param sellerFulfillmentOrderId The identifier assigned to the item by the seller when the fulfillment order was created.
	@return ApiSubmitFulfillmentOrderStatusUpdateRequest
*/
func (a *FbaOutboundAPIService) SubmitFulfillmentOrderStatusUpdate(ctx context.Context, sellerFulfillmentOrderId string) ApiSubmitFulfillmentOrderStatusUpdateRequest {
	return ApiSubmitFulfillmentOrderStatusUpdateRequest{
		ApiService:               a,
		ctx:                      ctx,
		sellerFulfillmentOrderId: sellerFulfillmentOrderId,
	}
}

// Execute executes the request
//
//	@return SubmitFulfillmentOrderStatusUpdateResponse
func (a *FbaOutboundAPIService) SubmitFulfillmentOrderStatusUpdateExecute(r ApiSubmitFulfillmentOrderStatusUpdateRequest) (*SubmitFulfillmentOrderStatusUpdateResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodPut
		localVarPostBody    interface{}
		formFiles           []formFile
		localVarReturnValue *SubmitFulfillmentOrderStatusUpdateResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "FbaOutboundAPIService.SubmitFulfillmentOrderStatusUpdate")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/fba/outbound/2020-07-01/fulfillmentOrders/{sellerFulfillmentOrderId}/status"
	localVarPath = strings.Replace(localVarPath, "{"+"sellerFulfillmentOrderId"+"}", url.PathEscape(parameterValueToString(r.sellerFulfillmentOrderId, "sellerFulfillmentOrderId")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.body == nil {
		return localVarReturnValue, nil, reportError("body is required and must be specified")
	}
	if strlen(r.sellerFulfillmentOrderId) > 40 {
		return localVarReturnValue, nil, reportError("sellerFulfillmentOrderId must have less than 40 elements")
	}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/json"}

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
	// body params
	localVarPostBody = r.body
	req, err := a.client.prepareRequest(r.ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, formFiles)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	if spapi.IsProductionEndpoint(req.URL.Hostname()) {
		return localVarReturnValue, nil, fmt.Errorf("SubmitFulfillmentOrderStatusUpdate requires a Selling Partner API sandbox endpoint")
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

type ApiUpdateFulfillmentOrderRequest struct {
	ctx                      context.Context
	ApiService               *FbaOutboundAPIService
	body                     *UpdateFulfillmentOrderRequest
	sellerFulfillmentOrderId string
}

// UpdateFulfillmentOrderRequest parameter
func (r ApiUpdateFulfillmentOrderRequest) Body(body UpdateFulfillmentOrderRequest) ApiUpdateFulfillmentOrderRequest {
	r.body = &body
	return r
}

func (r ApiUpdateFulfillmentOrderRequest) Execute() (*UpdateFulfillmentOrderResponse, *http.Response, error) {
	return r.ApiService.UpdateFulfillmentOrderExecute(r)
}

/*
UpdateFulfillmentOrder Method for UpdateFulfillmentOrder

Updates and/or requests shipment for a fulfillment order with an order hold on it.

**Usage Plan:**

| Rate (requests per second) | Burst |
| ---- | ---- |
| 2 | 30 |

The `x-amzn-RateLimit-Limit` response header returns the usage plan rate limits that were applied to the requested operation, when available. The table above indicates the default rate and burst values for this operation. Selling partners whose business demands require higher throughput may have higher rate and burst values than those shown here. For more information, refer to [Usage Plans and Rate Limits in the Selling Partner API](https://developer-docs.amazon.com/sp-api/docs/usage-plans-and-rate-limits-in-the-sp-api).

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param sellerFulfillmentOrderId The identifier assigned to the item by the seller when the fulfillment order was created.
	@return ApiUpdateFulfillmentOrderRequest
*/
func (a *FbaOutboundAPIService) UpdateFulfillmentOrder(ctx context.Context, sellerFulfillmentOrderId string) ApiUpdateFulfillmentOrderRequest {
	return ApiUpdateFulfillmentOrderRequest{
		ApiService:               a,
		ctx:                      ctx,
		sellerFulfillmentOrderId: sellerFulfillmentOrderId,
	}
}

// Execute executes the request
//
//	@return UpdateFulfillmentOrderResponse
func (a *FbaOutboundAPIService) UpdateFulfillmentOrderExecute(r ApiUpdateFulfillmentOrderRequest) (*UpdateFulfillmentOrderResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodPut
		localVarPostBody    interface{}
		formFiles           []formFile
		localVarReturnValue *UpdateFulfillmentOrderResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "FbaOutboundAPIService.UpdateFulfillmentOrder")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/fba/outbound/2020-07-01/fulfillmentOrders/{sellerFulfillmentOrderId}"
	localVarPath = strings.Replace(localVarPath, "{"+"sellerFulfillmentOrderId"+"}", url.PathEscape(parameterValueToString(r.sellerFulfillmentOrderId, "sellerFulfillmentOrderId")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.body == nil {
		return localVarReturnValue, nil, reportError("body is required and must be specified")
	}
	if strlen(r.sellerFulfillmentOrderId) > 40 {
		return localVarReturnValue, nil, reportError("sellerFulfillmentOrderId must have less than 40 elements")
	}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/json"}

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
	// body params
	localVarPostBody = r.body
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
