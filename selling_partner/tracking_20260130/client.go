// Package tracking_20260130 implements Amazon's Tracking API.
// Its models were generated with OpenAPI Generator 7.14.0 from
// https://github.com/amzn/selling-partner-api-models/blob/3677bb9d96f4450e6843f1f8207005e925d5c867/models/tracking-api-model/tracking_2026-01-30.json.
package tracking_20260130

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/4379711/amz-sdk/pkg"
	"github.com/4379711/amz-sdk/selling_partner/auth"
	"github.com/4379711/amz-sdk/selling_partner/internal/spapi"
)

const trackingScope = "sellingpartnerapi::shipments:track"

// APIClient sends requests to the Tracking API v2026-01-30.
type APIClient struct {
	cfg         *pkg.Configuration
	TrackingAPI *TrackingAPIService
}

func NewAPIClient(cfg *pkg.Configuration) *APIClient {
	return &APIClient{
		cfg:         cfg,
		TrackingAPI: &TrackingAPIService{cfg: cfg},
	}
}

func (c *APIClient) GetConfig() *pkg.Configuration { return c.cfg }

type TrackingAPIService struct {
	cfg *pkg.Configuration
}

type GenericOpenAPIError = spapi.ResponseError

type ApiGetShipmentTrackingRequest struct {
	ctx                     context.Context
	service                 *TrackingAPIService
	id                      string
	acsin                   string
	aftn                    string
	containerNumber         string
	houseBillOfLadingNumber string
	proNumber               string
	carrierTrackingNumber   string
	carrierCode             string
	acceptLanguage          string
}

// GetShipmentTracking retrieves tracking details for a US shipment using one identifier.
func (a *TrackingAPIService) GetShipmentTracking(ctx context.Context) ApiGetShipmentTrackingRequest {
	return ApiGetShipmentTrackingRequest{ctx: ctx, service: a}
}

func (r ApiGetShipmentTrackingRequest) Id(id string) ApiGetShipmentTrackingRequest {
	r.id = id
	return r
}

func (r ApiGetShipmentTrackingRequest) Acsin(acsin string) ApiGetShipmentTrackingRequest {
	r.acsin = acsin
	return r
}

func (r ApiGetShipmentTrackingRequest) Aftn(aftn string) ApiGetShipmentTrackingRequest {
	r.aftn = aftn
	return r
}

func (r ApiGetShipmentTrackingRequest) ContainerNumber(number string) ApiGetShipmentTrackingRequest {
	r.containerNumber = number
	return r
}

func (r ApiGetShipmentTrackingRequest) HouseBillOfLadingNumber(number string) ApiGetShipmentTrackingRequest {
	r.houseBillOfLadingNumber = number
	return r
}

func (r ApiGetShipmentTrackingRequest) ProNumber(number string) ApiGetShipmentTrackingRequest {
	r.proNumber = number
	return r
}

func (r ApiGetShipmentTrackingRequest) CarrierTrackingTrackingNumber(number string) ApiGetShipmentTrackingRequest {
	r.carrierTrackingNumber = number
	return r
}

func (r ApiGetShipmentTrackingRequest) CarrierTrackingCarrierCode(code string) ApiGetShipmentTrackingRequest {
	r.carrierCode = code
	return r
}

func (r ApiGetShipmentTrackingRequest) AcceptLanguage(language string) ApiGetShipmentTrackingRequest {
	r.acceptLanguage = language
	return r
}

func (r ApiGetShipmentTrackingRequest) Execute() (*GetShipmentTrackingResponse, *http.Response, error) {
	identifiers := map[string]string{
		"id":                             r.id,
		"acsin":                          r.acsin,
		"aftn":                           r.aftn,
		"containerNumber":                r.containerNumber,
		"houseBillOfLadingNumber":        r.houseBillOfLadingNumber,
		"proNumber":                      r.proNumber,
		"carrierTracking.trackingNumber": r.carrierTrackingNumber,
	}
	query := make(url.Values)
	for name, value := range identifiers {
		if value != "" {
			query.Set(name, value)
		}
	}
	if len(query) != 1 {
		return nil, nil, errors.New("GetShipmentTracking: exactly one tracking identifier is required")
	}
	if r.carrierCode != "" {
		if r.carrierTrackingNumber == "" {
			return nil, nil, errors.New("GetShipmentTracking: carrier code requires a carrier tracking number")
		}
		query.Set("carrierTracking.carrierCode", r.carrierCode)
	}

	options := spapi.Request{
		Operation: "TrackingAPIService.GetShipmentTracking",
		Method:    http.MethodGet,
		Path:      "/tracking/2026-01-30/shipments/track",
		Query:     query,
	}
	if r.acceptLanguage != "" {
		options.Headers = map[string]string{"Accept-Language": r.acceptLanguage}
	}
	var result GetShipmentTrackingResponse
	ctx := auth.WithGrantlessScope(r.ctx, trackingScope)
	resp, err := spapi.Execute(ctx, r.service.cfg, options, &result, &ErrorList{})
	if err != nil {
		return nil, resp, err
	}
	return &result, resp, nil
}
