package fulfillment_outbound_20260704

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/4379711/amz-sdk/selling_partner/internal/spapi"
)

const (
	outboundPath = "/fulfillment/outbound/2026-07-04"
	ordersPath   = outboundPath + "/orders"
)

// CreateOrderResult holds the result selected by the HTTP status code.
type CreateOrderResult struct {
	Order    *CreateOrderResponse
	Accepted *CreateOrderAcceptedResponse
}

// CancelOrderResponse represents an accepted request to cancel an order.
type CancelOrderResponse struct{}

// UpdateOrderResponse represents an accepted request to update an order.
type UpdateOrderResponse struct{}

type ApiGetOrderPreviewRequest struct {
	request
	body *GetOrderPreviewRequest
}

// GetOrderPreview retrieves fulfillment previews using the supplied shipping criteria.
func (a *FulfillmentOutboundAPIService) GetOrderPreview(ctx context.Context) ApiGetOrderPreviewRequest {
	return ApiGetOrderPreviewRequest{
		request: request{ctx: ctx, service: a},
	}
}

// FulfillmentServiceId sets the fulfillment service to use for this operation.
func (r ApiGetOrderPreviewRequest) FulfillmentServiceId(serviceID string) ApiGetOrderPreviewRequest {
	r.serviceID = &serviceID
	return r
}

func (r ApiGetOrderPreviewRequest) Body(body GetOrderPreviewRequest) ApiGetOrderPreviewRequest {
	r.body = &body
	return r
}

func (r ApiGetOrderPreviewRequest) Execute() (*GetOrderPreviewResponse, *http.Response, error) {
	if r.body == nil {
		return nil, nil, fmt.Errorf("GetOrderPreview: body is required")
	}
	options := spapi.Request{
		Operation: "GetOrderPreview",
		Method:    http.MethodPost,
		Path:      outboundPath + "/previews",
		Body:      r.body,
	}
	return execute[GetOrderPreviewResponse](r.request, options)
}

type ApiGetOffersRequest struct {
	request
	body *GetOffersRequest
}

// GetOffers retrieves delivery options and their estimated delivery dates.
func (a *FulfillmentOutboundAPIService) GetOffers(ctx context.Context) ApiGetOffersRequest {
	return ApiGetOffersRequest{
		request: request{ctx: ctx, service: a},
	}
}

// FulfillmentServiceId sets the fulfillment service to use for this operation.
func (r ApiGetOffersRequest) FulfillmentServiceId(serviceID string) ApiGetOffersRequest {
	r.serviceID = &serviceID
	return r
}

func (r ApiGetOffersRequest) Body(body GetOffersRequest) ApiGetOffersRequest {
	r.body = &body
	return r
}

func (r ApiGetOffersRequest) Execute() (*GetOffersResponse, *http.Response, error) {
	if r.body == nil {
		return nil, nil, fmt.Errorf("GetOffers: body is required")
	}
	options := spapi.Request{
		Operation: "GetOffers",
		Method:    http.MethodPost,
		Path:      outboundPath + "/offers",
		Body:      r.body,
	}
	return execute[GetOffersResponse](r.request, options)
}

type ApiCancelOrderRequest struct {
	request
	orderID string
}

// CancelOrder requests cancellation of a fulfillment order.
func (a *FulfillmentOutboundAPIService) CancelOrder(ctx context.Context, orderID string) ApiCancelOrderRequest {
	return ApiCancelOrderRequest{
		request: request{ctx: ctx, service: a},
		orderID: orderID,
	}
}

// FulfillmentServiceId sets the fulfillment service to use for this operation.
func (r ApiCancelOrderRequest) FulfillmentServiceId(serviceID string) ApiCancelOrderRequest {
	r.serviceID = &serviceID
	return r
}

func (r ApiCancelOrderRequest) Execute() (*CancelOrderResponse, *http.Response, error) {
	if r.orderID == "" {
		return nil, nil, fmt.Errorf("CancelOrder: orderId is required")
	}
	options := spapi.Request{
		Operation: "CancelOrder",
		Method:    http.MethodPut,
		Path:      ordersPath + "/" + url.PathEscape(r.orderID) + "/cancel",
	}
	resp, err := r.execute(options, nil)
	if err != nil {
		return nil, resp, err
	}
	return &CancelOrderResponse{}, resp, nil
}

type ApiUpdateOrderStatusRequest struct {
	request
	orderID string
	body    *UpdateOrderStatusRequest
}

// UpdateOrderStatus changes the order status in the dynamic sandbox.
func (a *FulfillmentOutboundAPIService) UpdateOrderStatus(ctx context.Context, orderID string) ApiUpdateOrderStatusRequest {
	return ApiUpdateOrderStatusRequest{
		request: request{ctx: ctx, service: a},
		orderID: orderID,
	}
}

// FulfillmentServiceId sets the fulfillment service to use for this operation.
func (r ApiUpdateOrderStatusRequest) FulfillmentServiceId(serviceID string) ApiUpdateOrderStatusRequest {
	r.serviceID = &serviceID
	return r
}

func (r ApiUpdateOrderStatusRequest) Body(body UpdateOrderStatusRequest) ApiUpdateOrderStatusRequest {
	r.body = &body
	return r
}

func (r ApiUpdateOrderStatusRequest) Execute() (*http.Response, error) {
	if r.orderID == "" {
		return nil, fmt.Errorf("UpdateOrderStatus: orderId is required")
	}
	if r.body == nil {
		return nil, fmt.Errorf("UpdateOrderStatus: body is required")
	}
	options := spapi.Request{
		Operation:   "UpdateOrderStatus",
		Method:      http.MethodPut,
		Path:        ordersPath + "/" + url.PathEscape(r.orderID) + "/status",
		Body:        r.body,
		SandboxOnly: true,
	}
	return r.execute(options, nil)
}

type ApiUpdatePackageRequest struct {
	request
	orderID   string
	packageID string
	body      *UpdatePackageRequest
}

// UpdatePackage changes package information in the dynamic sandbox.
func (a *FulfillmentOutboundAPIService) UpdatePackage(ctx context.Context, orderID string, packageID string) ApiUpdatePackageRequest {
	return ApiUpdatePackageRequest{
		request:   request{ctx: ctx, service: a},
		orderID:   orderID,
		packageID: packageID,
	}
}

// FulfillmentServiceId sets the fulfillment service to use for this operation.
func (r ApiUpdatePackageRequest) FulfillmentServiceId(serviceID string) ApiUpdatePackageRequest {
	r.serviceID = &serviceID
	return r
}

func (r ApiUpdatePackageRequest) Body(body UpdatePackageRequest) ApiUpdatePackageRequest {
	r.body = &body
	return r
}

func (r ApiUpdatePackageRequest) Execute() (*http.Response, error) {
	if r.orderID == "" {
		return nil, fmt.Errorf("UpdatePackage: orderId is required")
	}
	if r.packageID == "" {
		return nil, fmt.Errorf("UpdatePackage: packageId is required")
	}
	if r.body == nil {
		return nil, fmt.Errorf("UpdatePackage: body is required")
	}
	options := spapi.Request{
		Operation:   "UpdatePackage",
		Method:      http.MethodPut,
		Path:        ordersPath + "/" + url.PathEscape(r.orderID) + "/packages/" + url.PathEscape(r.packageID),
		Body:        r.body,
		SandboxOnly: true,
	}
	return r.execute(options, nil)
}

type ApiUpdateOrderRequest struct {
	request
	orderID string
	body    *UpdateOrderRequest
}

// UpdateOrder updates an order that is on hold.
func (a *FulfillmentOutboundAPIService) UpdateOrder(ctx context.Context, orderID string) ApiUpdateOrderRequest {
	return ApiUpdateOrderRequest{
		request: request{ctx: ctx, service: a},
		orderID: orderID,
	}
}

// FulfillmentServiceId sets the fulfillment service to use for this operation.
func (r ApiUpdateOrderRequest) FulfillmentServiceId(serviceID string) ApiUpdateOrderRequest {
	r.serviceID = &serviceID
	return r
}

func (r ApiUpdateOrderRequest) Body(body UpdateOrderRequest) ApiUpdateOrderRequest {
	r.body = &body
	return r
}

func (r ApiUpdateOrderRequest) Execute() (*UpdateOrderResponse, *http.Response, error) {
	if r.orderID == "" {
		return nil, nil, fmt.Errorf("UpdateOrder: orderId is required")
	}
	if r.body == nil {
		return nil, nil, fmt.Errorf("UpdateOrder: body is required")
	}
	options := spapi.Request{
		Operation: "UpdateOrder",
		Method:    http.MethodPut,
		Path:      ordersPath + "/" + url.PathEscape(r.orderID),
		Body:      r.body,
	}
	resp, err := r.execute(options, nil)
	if err != nil {
		return nil, resp, err
	}
	return &UpdateOrderResponse{}, resp, nil
}

type ApiGetOrderRequest struct {
	request
	orderID   string
	shipments *string
}

// GetOrder retrieves a fulfillment order and optionally its shipments.
func (a *FulfillmentOutboundAPIService) GetOrder(ctx context.Context, orderID string) ApiGetOrderRequest {
	return ApiGetOrderRequest{
		request: request{ctx: ctx, service: a},
		orderID: orderID,
	}
}

// FulfillmentServiceId sets the fulfillment service to use for this operation.
func (r ApiGetOrderRequest) FulfillmentServiceId(serviceID string) ApiGetOrderRequest {
	r.serviceID = &serviceID
	return r
}

func (r ApiGetOrderRequest) Shipments(value string) ApiGetOrderRequest {
	r.shipments = &value
	return r
}

func (r ApiGetOrderRequest) Execute() (*GetOrderResponse, *http.Response, error) {
	if r.orderID == "" {
		return nil, nil, fmt.Errorf("GetOrder: orderId is required")
	}
	query := make(url.Values)
	if r.shipments != nil {
		query.Set("shipments", *r.shipments)
	}

	options := spapi.Request{
		Operation: "GetOrder",
		Method:    http.MethodGet,
		Path:      ordersPath + "/" + url.PathEscape(r.orderID),
		Query:     query,
	}
	return execute[GetOrderResponse](r.request, options)
}

type ApiListOrdersRequest struct {
	request
	updatedAfter *time.Time
	pageToken    *string
	shipments    *string
}

// ListOrders lists fulfillment orders matching the supplied filters.
func (a *FulfillmentOutboundAPIService) ListOrders(ctx context.Context) ApiListOrdersRequest {
	return ApiListOrdersRequest{
		request: request{ctx: ctx, service: a},
	}
}

// FulfillmentServiceId sets the fulfillment service to use for this operation.
func (r ApiListOrdersRequest) FulfillmentServiceId(serviceID string) ApiListOrdersRequest {
	r.serviceID = &serviceID
	return r
}

func (r ApiListOrdersRequest) UpdatedAfter(value time.Time) ApiListOrdersRequest {
	r.updatedAfter = &value
	return r
}

func (r ApiListOrdersRequest) PageToken(value string) ApiListOrdersRequest {
	r.pageToken = &value
	return r
}

func (r ApiListOrdersRequest) Shipments(value string) ApiListOrdersRequest {
	r.shipments = &value
	return r
}

func (r ApiListOrdersRequest) Execute() (*ListOrdersResponse, *http.Response, error) {
	query := make(url.Values)
	if r.updatedAfter != nil {
		query.Set("updatedAfter", r.updatedAfter.Format(time.RFC3339Nano))
	}
	if r.pageToken != nil {
		query.Set("pageToken", *r.pageToken)
	}
	if r.shipments != nil {
		query.Set("shipments", *r.shipments)
	}

	options := spapi.Request{
		Operation: "ListOrders",
		Method:    http.MethodGet,
		Path:      ordersPath,
		Query:     query,
	}
	return execute[ListOrdersResponse](r.request, options)
}

type ApiCreateOrderRequest struct {
	request
	body *CreateOrderRequest
}

// CreateOrder requests fulfillment of an order, which Amazon can process asynchronously.
func (a *FulfillmentOutboundAPIService) CreateOrder(ctx context.Context) ApiCreateOrderRequest {
	return ApiCreateOrderRequest{
		request: request{ctx: ctx, service: a},
	}
}

// FulfillmentServiceId sets the fulfillment service to use for this operation.
func (r ApiCreateOrderRequest) FulfillmentServiceId(serviceID string) ApiCreateOrderRequest {
	r.serviceID = &serviceID
	return r
}

func (r ApiCreateOrderRequest) Body(body CreateOrderRequest) ApiCreateOrderRequest {
	r.body = &body
	return r
}

func (r ApiCreateOrderRequest) Execute() (*CreateOrderResult, *http.Response, error) {
	if r.body == nil {
		return nil, nil, fmt.Errorf("CreateOrder: body is required")
	}
	options := spapi.Request{
		Operation: "CreateOrder",
		Method:    http.MethodPost,
		Path:      ordersPath,
		Body:      r.body,
	}
	var raw json.RawMessage
	resp, err := r.execute(options, &raw)
	if err != nil {
		return nil, resp, err
	}

	result := &CreateOrderResult{}
	switch resp.StatusCode {
	case http.StatusOK:
		result.Order = &CreateOrderResponse{}
		err = json.Unmarshal(raw, result.Order)
	case http.StatusAccepted:
		result.Accepted = &CreateOrderAcceptedResponse{}
		err = json.Unmarshal(raw, result.Accepted)
	default:
		return nil, resp, fmt.Errorf("CreateOrder: unexpected success status %d", resp.StatusCode)
	}
	if err != nil {
		return nil, resp, fmt.Errorf("CreateOrder: decode response: %w", err)
	}
	return result, resp, nil
}
