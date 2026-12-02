package sb_v4

import (
	"bytes"
	"context"
	"io"
	"net/http"
)

const collectionMediaType = "application/vnd.sbadresource.v4+json"

// BrandCollectionLandingPageType specifies where a manual collection ad leads.
type BrandCollectionLandingPageType string

const (
	BrandCollectionLandingPageProductList BrandCollectionLandingPageType = "PRODUCT_LIST"
	BrandCollectionLandingPageStore       BrandCollectionLandingPageType = "STORE"
)

type BrandCollectionLandingPage struct {
	PageType BrandCollectionLandingPageType `json:"pageType,omitempty"`
	URL      *string                        `json:"url,omitempty"`
}

type CreateAutoCollectionCreative struct {
	// Use a pointer to an empty slice to clear exclusions when updating a creative.
	ASINExclusions   *[]string      `json:"asinExclusions,omitempty"`
	BrandLogoAssetID *string        `json:"brandLogoAssetID,omitempty"`
	BrandLogoCrop    *BrandLogoCrop `json:"brandLogoCrop,omitempty"`
	BrandName        string         `json:"brandName"`
}

type CreateManualCollectionCreative struct {
	ASINs            []string                    `json:"asins"`
	BrandLogoAssetID *string                     `json:"brandLogoAssetID,omitempty"`
	BrandLogoCrop    *BrandLogoCrop              `json:"brandLogoCrop,omitempty"`
	BrandName        string                      `json:"brandName"`
	LandingPage      *BrandCollectionLandingPage `json:"landingPage,omitempty"`
	Title            *string                     `json:"title,omitempty"`
}

type CreateAutoCollectionAd struct {
	AdGroupID string                       `json:"adGroupId"`
	Creative  CreateAutoCollectionCreative `json:"creative"`
	Name      string                       `json:"name"`
	State     CreateOrUpdateEntityState    `json:"state"`
}

type CreateManualCollectionAd struct {
	AdGroupID string                         `json:"adGroupId"`
	Creative  CreateManualCollectionCreative `json:"creative"`
	Name      string                         `json:"name"`
	State     CreateOrUpdateEntityState      `json:"state"`
}

type UpdateAutoCollectionAd struct {
	AdID     string                       `json:"adId"`
	Creative CreateAutoCollectionCreative `json:"creative"`
}

type UpdateManualCollectionAd struct {
	AdID     string                         `json:"adId"`
	Creative CreateManualCollectionCreative `json:"creative"`
}

type CreateSponsoredBrandsAutoCollectionAdsRequestContent struct {
	Ads []CreateAutoCollectionAd `json:"ads"`
}

type CreateSponsoredBrandsManualCollectionAdsRequestContent struct {
	Ads []CreateManualCollectionAd `json:"ads"`
}

type UpdateSponsoredBrandsAutoCollectionAdsRequestContent struct {
	Ads []UpdateAutoCollectionAd `json:"ads"`
}

type UpdateSponsoredBrandsManualCollectionAdsRequestContent struct {
	Ads []UpdateManualCollectionAd `json:"ads"`
}

type CreateCollectionAdsResponse struct {
	Ads *BulkAdOperationResponse `json:"ads,omitempty"`
}

type UpdateCollectionAdsResponse struct {
	Creatives *BulkCreativeResponse `json:"creatives,omitempty"`
}

type BulkCreativeResponse struct {
	Error   []CreativeFailureResponseItem `json:"error,omitempty"`
	Success []CreativeSuccessResponseItem `json:"success,omitempty"`
}

type CreativeFailureResponseItem struct {
	Errors []CreativeMutationError `json:"errors,omitempty"`
	Index  float64                 `json:"index"`
}

type CreativeSuccessResponseItem struct {
	AdID            string  `json:"adId"`
	CreativeVersion *string `json:"creativeVersion,omitempty"`
	Index           float64 `json:"index"`
}

type CreativeMutationError struct {
	ErrorType  string                      `json:"errorType"`
	ErrorValue CreativeMutationErrorDetail `json:"errorValue"`
}

type CreativeMutationErrorDetail struct {
	OtherError *OtherError `json:"otherError,omitempty"`
	RangeError *RangeError `json:"rangeError,omitempty"`
}

type ApiCreateSponsoredBrandsAutoCollectionAdsRequest = CollectionRequest[CreateSponsoredBrandsAutoCollectionAdsRequestContent, CreateCollectionAdsResponse]
type ApiCreateSponsoredBrandsManualCollectionAdsRequest = CollectionRequest[CreateSponsoredBrandsManualCollectionAdsRequestContent, CreateCollectionAdsResponse]
type ApiUpdateSponsoredBrandsAutoCollectionAdsRequest = CollectionRequest[UpdateSponsoredBrandsAutoCollectionAdsRequestContent, UpdateCollectionAdsResponse]
type ApiUpdateSponsoredBrandsManualCollectionAdsRequest = CollectionRequest[UpdateSponsoredBrandsManualCollectionAdsRequestContent, UpdateCollectionAdsResponse]

// CollectionRequest builds a Sponsored Brands collection creation or creative update.
type CollectionRequest[Input, Output any] struct {
	ctx       context.Context
	client    *APIClient
	operation string
	path      string
	body      *Input
}

func (r CollectionRequest[Input, Output]) Body(body Input) CollectionRequest[Input, Output] {
	r.body = &body
	return r
}

func (r CollectionRequest[Input, Output]) Execute() (*Output, *http.Response, error) {
	if r.body == nil {
		return nil, nil, reportError("request body is required")
	}
	baseURL, err := r.client.cfg.ServerURLWithContext(r.ctx, r.operation)
	if err != nil {
		return nil, nil, err
	}
	headers := map[string]string{"Accept": collectionMediaType, "Content-Type": collectionMediaType}
	request, err := r.client.prepareRequest(r.ctx, baseURL+r.path, http.MethodPost, r.body, headers, nil, nil, nil)
	if err != nil {
		return nil, nil, err
	}
	response, err := r.client.callAPI(request)
	if err != nil {
		return nil, response, err
	}
	payload, err := io.ReadAll(response.Body)
	response.Body.Close()
	response.Body = io.NopCloser(bytes.NewReader(payload))
	if err != nil {
		return nil, response, err
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, response, collectionResponseError(r.client, response, payload)
	}
	var result Output
	if err := r.client.decode(&result, payload, response.Header.Get("Content-Type")); err != nil {
		return nil, response, err
	}
	return &result, response, nil
}

func collectionResponseError(client *APIClient, response *http.Response, payload []byte) error {
	apiErr := &GenericOpenAPIError{body: payload, error: response.Status}
	var model any
	switch response.StatusCode {
	case http.StatusBadRequest:
		model = &InvalidArgumentExceptionResponseContent{}
	case http.StatusUnauthorized:
		model = &UnauthorizedExceptionResponseContent{}
	case http.StatusForbidden:
		model = &AccessDeniedExceptionResponseContent{}
	case http.StatusTooManyRequests:
		model = &ThrottlingExceptionResponseContent{}
	case http.StatusInternalServerError:
		model = &InternalServerExceptionResponseContent{}
	}
	if model != nil && len(payload) != 0 && client.decode(model, payload, response.Header.Get("Content-Type")) == nil {
		apiErr.model = model
	}
	return apiErr
}

func (a *AdsAPIService) CreateSponsoredBrandsAutoCollectionAds(ctx context.Context) ApiCreateSponsoredBrandsAutoCollectionAdsRequest {
	return ApiCreateSponsoredBrandsAutoCollectionAdsRequest{
		ctx: ctx, client: a.client,
		operation: "AdsAPIService.CreateSponsoredBrandsAutoCollectionAds",
		path:      "/sb/v4/ads/autoCollection",
	}
}

func (a *AdsAPIService) CreateSponsoredBrandsManualCollectionAds(ctx context.Context) ApiCreateSponsoredBrandsManualCollectionAdsRequest {
	return ApiCreateSponsoredBrandsManualCollectionAdsRequest{
		ctx: ctx, client: a.client,
		operation: "AdsAPIService.CreateSponsoredBrandsManualCollectionAds",
		path:      "/sb/v4/ads/manualCollection",
	}
}

func (a *AdCreativesAPIService) UpdateSponsoredBrandsAutoCollectionAds(ctx context.Context) ApiUpdateSponsoredBrandsAutoCollectionAdsRequest {
	return ApiUpdateSponsoredBrandsAutoCollectionAdsRequest{
		ctx: ctx, client: a.client,
		operation: "AdCreativesAPIService.UpdateSponsoredBrandsAutoCollectionAds",
		path:      "/sb/ads/creatives/autoCollection",
	}
}

func (a *AdCreativesAPIService) UpdateSponsoredBrandsManualCollectionAds(ctx context.Context) ApiUpdateSponsoredBrandsManualCollectionAdsRequest {
	return ApiUpdateSponsoredBrandsManualCollectionAdsRequest{
		ctx: ctx, client: a.client,
		operation: "AdCreativesAPIService.UpdateSponsoredBrandsManualCollectionAds",
		path:      "/sb/ads/creatives/manualCollection",
	}
}
