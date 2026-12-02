package ams_v2

import (
	"context"
	"net/http"

	"github.com/4379711/amz-sdk/advertising/internal/adsapi"
	"github.com/4379711/amz-sdk/pkg"
)

// APIClient shares the caller's regional configuration and authenticated transport.
type APIClient struct {
	cfg *pkg.Configuration

	StreamSubscriptionsAPI *StreamSubscriptionsAPIService
}

type StreamSubscriptionsAPIService struct {
	client *APIClient
}

func NewAPIClient(cfg *pkg.Configuration) *APIClient {
	client := &APIClient{cfg: cfg}
	client.StreamSubscriptionsAPI = &StreamSubscriptionsAPIService{client: client}
	return client
}

func (c *APIClient) GetConfig() *pkg.Configuration {
	return c.cfg
}

type GenericOpenAPIError = adsapi.GenericOpenAPIError
type ErrorResponse = adsapi.ErrorResponse

type ApiCreateStreamSubscriptionRequest struct {
	ctx        context.Context
	ApiService *StreamSubscriptionsAPIService
	body       *CreateStreamSubscriptionRequest
}

func (a *StreamSubscriptionsAPIService) CreateStreamSubscription(ctx context.Context) ApiCreateStreamSubscriptionRequest {
	return ApiCreateStreamSubscriptionRequest{ctx: ctx, ApiService: a}
}

func (r ApiCreateStreamSubscriptionRequest) CreateStreamSubscriptionRequest(body CreateStreamSubscriptionRequest) ApiCreateStreamSubscriptionRequest {
	r.body = &body
	return r
}

func (r ApiCreateStreamSubscriptionRequest) Execute() (*StreamSubscriptionMultiStatusResponse, *http.Response, error) {
	return r.ApiService.CreateStreamSubscriptionExecute(r)
}

func (a *StreamSubscriptionsAPIService) CreateStreamSubscriptionExecute(r ApiCreateStreamSubscriptionRequest) (*StreamSubscriptionMultiStatusResponse, *http.Response, error) {
	return adsapi.Post[StreamSubscriptionMultiStatusResponse](r.ctx, a.client.cfg, "StreamSubscriptionsAPIService.CreateStreamSubscription", "/adsApi/v1/create/streamSubscriptions", r.body)
}

type ApiRetrieveStreamSubscriptionRequest struct {
	ctx        context.Context
	ApiService *StreamSubscriptionsAPIService
	body       *RetrieveStreamSubscriptionRequest
}

func (a *StreamSubscriptionsAPIService) RetrieveStreamSubscription(ctx context.Context) ApiRetrieveStreamSubscriptionRequest {
	return ApiRetrieveStreamSubscriptionRequest{ctx: ctx, ApiService: a}
}

func (r ApiRetrieveStreamSubscriptionRequest) RetrieveStreamSubscriptionRequest(body RetrieveStreamSubscriptionRequest) ApiRetrieveStreamSubscriptionRequest {
	r.body = &body
	return r
}

func (r ApiRetrieveStreamSubscriptionRequest) Execute() (*StreamSubscriptionMultiStatusResponse, *http.Response, error) {
	return r.ApiService.RetrieveStreamSubscriptionExecute(r)
}

func (a *StreamSubscriptionsAPIService) RetrieveStreamSubscriptionExecute(r ApiRetrieveStreamSubscriptionRequest) (*StreamSubscriptionMultiStatusResponse, *http.Response, error) {
	return adsapi.Post[StreamSubscriptionMultiStatusResponse](r.ctx, a.client.cfg, "StreamSubscriptionsAPIService.RetrieveStreamSubscription", "/adsApi/v1/retrieve/streamSubscriptions", r.body)
}

type ApiDeleteStreamSubscriptionRequest struct {
	ctx        context.Context
	ApiService *StreamSubscriptionsAPIService
	body       *DeleteStreamSubscriptionRequest
}

func (a *StreamSubscriptionsAPIService) DeleteStreamSubscription(ctx context.Context) ApiDeleteStreamSubscriptionRequest {
	return ApiDeleteStreamSubscriptionRequest{ctx: ctx, ApiService: a}
}

func (r ApiDeleteStreamSubscriptionRequest) DeleteStreamSubscriptionRequest(body DeleteStreamSubscriptionRequest) ApiDeleteStreamSubscriptionRequest {
	r.body = &body
	return r
}

func (r ApiDeleteStreamSubscriptionRequest) Execute() (*StreamSubscriptionMultiStatusResponse, *http.Response, error) {
	return r.ApiService.DeleteStreamSubscriptionExecute(r)
}

func (a *StreamSubscriptionsAPIService) DeleteStreamSubscriptionExecute(r ApiDeleteStreamSubscriptionRequest) (*StreamSubscriptionMultiStatusResponse, *http.Response, error) {
	return adsapi.Post[StreamSubscriptionMultiStatusResponse](r.ctx, a.client.cfg, "StreamSubscriptionsAPIService.DeleteStreamSubscription", "/adsApi/v1/delete/streamSubscriptions", r.body)
}

type ApiQueryStreamSubscriptionRequest struct {
	ctx        context.Context
	ApiService *StreamSubscriptionsAPIService
	body       *QueryStreamSubscriptionRequest
}

func (a *StreamSubscriptionsAPIService) QueryStreamSubscription(ctx context.Context) ApiQueryStreamSubscriptionRequest {
	return ApiQueryStreamSubscriptionRequest{ctx: ctx, ApiService: a}
}

func (r ApiQueryStreamSubscriptionRequest) QueryStreamSubscriptionRequest(body QueryStreamSubscriptionRequest) ApiQueryStreamSubscriptionRequest {
	r.body = &body
	return r
}

func (r ApiQueryStreamSubscriptionRequest) Execute() (*StreamSubscriptionSuccessResponse, *http.Response, error) {
	return r.ApiService.QueryStreamSubscriptionExecute(r)
}

func (a *StreamSubscriptionsAPIService) QueryStreamSubscriptionExecute(r ApiQueryStreamSubscriptionRequest) (*StreamSubscriptionSuccessResponse, *http.Response, error) {
	return adsapi.Post[StreamSubscriptionSuccessResponse](r.ctx, a.client.cfg, "StreamSubscriptionsAPIService.QueryStreamSubscription", "/adsApi/v1/query/streamSubscriptions", r.body)
}
