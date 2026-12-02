// Package fulfillment_outbound_20260704 implements Amazon's Fulfillment Outbound API.
// Its models were generated with OpenAPI Generator 7.14.0 from
// https://github.com/amzn/selling-partner-api-models/blob/185fbc86a87c4718018c421b69600cad93edd765/models/fulfillment-outbound-api-model/fulfillmentOutbound_2026-07-04.json.
package fulfillment_outbound_20260704

import (
	"context"
	"net/http"

	"github.com/4379711/amz-sdk/pkg"
	"github.com/4379711/amz-sdk/selling_partner/internal/spapi"
)

// APIClient sends requests to the Fulfillment Outbound API v2026-07-04.
type APIClient struct {
	cfg                    *pkg.Configuration
	FulfillmentOutboundAPI *FulfillmentOutboundAPIService
}

func NewAPIClient(cfg *pkg.Configuration) *APIClient {
	return &APIClient{
		cfg:                    cfg,
		FulfillmentOutboundAPI: &FulfillmentOutboundAPIService{cfg: cfg},
	}
}

func (c *APIClient) GetConfig() *pkg.Configuration { return c.cfg }

type FulfillmentOutboundAPIService struct {
	cfg *pkg.Configuration
}

type GenericOpenAPIError = spapi.ResponseError

type request struct {
	ctx       context.Context
	service   *FulfillmentOutboundAPIService
	serviceID *string
}

func (r request) execute(options spapi.Request, result any) (*http.Response, error) {
	options.Operation = "FulfillmentOutboundAPIService." + options.Operation
	if r.serviceID != nil {
		options.Headers = map[string]string{"x-amzn-fulfillment-service-id": *r.serviceID}
	}
	return spapi.Execute(r.ctx, r.service.cfg, options, result, &ErrorList{})
}

func execute[T any](r request, options spapi.Request) (*T, *http.Response, error) {
	var result T
	resp, err := r.execute(options, &result)
	if err != nil {
		return nil, resp, err
	}
	return &result, resp, nil
}
