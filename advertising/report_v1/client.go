package report_v1

import (
	"context"
	"net/http"

	"github.com/4379711/amz-sdk/advertising/internal/adsapi"
	"github.com/4379711/amz-sdk/pkg"
)

// APIClient shares the caller's regional configuration and authenticated transport.
type APIClient struct {
	cfg *pkg.Configuration

	ReportsAPI *ReportsAPIService
}

type ReportsAPIService struct {
	client *APIClient
}

func NewAPIClient(cfg *pkg.Configuration) *APIClient {
	client := &APIClient{cfg: cfg}
	client.ReportsAPI = &ReportsAPIService{client: client}
	return client
}

func (c *APIClient) GetConfig() *pkg.Configuration {
	return c.cfg
}

type GenericOpenAPIError = adsapi.GenericOpenAPIError
type ErrorResponse = adsapi.ErrorResponse

type ApiCreateReportRequest struct {
	ctx        context.Context
	ApiService *ReportsAPIService
	body       *CreateReportRequest
}

func (a *ReportsAPIService) CreateReport(ctx context.Context) ApiCreateReportRequest {
	return ApiCreateReportRequest{ctx: ctx, ApiService: a}
}

func (r ApiCreateReportRequest) CreateReportRequest(body CreateReportRequest) ApiCreateReportRequest {
	r.body = &body
	return r
}

func (r ApiCreateReportRequest) Execute() (*ReportMultiStatusResponse, *http.Response, error) {
	return r.ApiService.CreateReportExecute(r)
}

func (a *ReportsAPIService) CreateReportExecute(r ApiCreateReportRequest) (*ReportMultiStatusResponse, *http.Response, error) {
	return adsapi.Post[ReportMultiStatusResponse](r.ctx, a.client.cfg, "ReportsAPIService.CreateReport", "/adsApi/v1/create/reports", r.body)
}

type ApiRetrieveReportRequest struct {
	ctx        context.Context
	ApiService *ReportsAPIService
	body       *RetrieveReportRequest
}

func (a *ReportsAPIService) RetrieveReport(ctx context.Context) ApiRetrieveReportRequest {
	return ApiRetrieveReportRequest{ctx: ctx, ApiService: a}
}

func (r ApiRetrieveReportRequest) RetrieveReportRequest(body RetrieveReportRequest) ApiRetrieveReportRequest {
	r.body = &body
	return r
}

func (r ApiRetrieveReportRequest) Execute() (*ReportMultiStatusResponse, *http.Response, error) {
	return r.ApiService.RetrieveReportExecute(r)
}

func (a *ReportsAPIService) RetrieveReportExecute(r ApiRetrieveReportRequest) (*ReportMultiStatusResponse, *http.Response, error) {
	return adsapi.Post[ReportMultiStatusResponse](r.ctx, a.client.cfg, "ReportsAPIService.RetrieveReport", "/adsApi/v1/retrieve/reports", r.body)
}

type ApiDeleteReportRequest struct {
	ctx        context.Context
	ApiService *ReportsAPIService
	body       *DeleteReportRequest
}

func (a *ReportsAPIService) DeleteReport(ctx context.Context) ApiDeleteReportRequest {
	return ApiDeleteReportRequest{ctx: ctx, ApiService: a}
}

func (r ApiDeleteReportRequest) DeleteReportRequest(body DeleteReportRequest) ApiDeleteReportRequest {
	r.body = &body
	return r
}

func (r ApiDeleteReportRequest) Execute() (*ReportMultiStatusResponse, *http.Response, error) {
	return r.ApiService.DeleteReportExecute(r)
}

func (a *ReportsAPIService) DeleteReportExecute(r ApiDeleteReportRequest) (*ReportMultiStatusResponse, *http.Response, error) {
	return adsapi.Post[ReportMultiStatusResponse](r.ctx, a.client.cfg, "ReportsAPIService.DeleteReport", "/adsApi/v1/delete/reports", r.body)
}
