package sb_v4

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/4379711/amz-sdk/pkg"
)

func TestCollectionCreativeUpdateSendsExplicitlyEmptyExclusions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/sb/ads/creatives/autoCollection" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Accept") != collectionMediaType || r.Header.Get("Content-Type") != collectionMediaType {
			t.Errorf("unexpected media headers: %v", r.Header)
		}
		var body UpdateSponsoredBrandsAutoCollectionAdsRequestContent
		err := json.NewDecoder(r.Body).Decode(&body)
		if err != nil || len(body.Ads) != 1 || body.Ads[0].AdID != "123" {
			t.Errorf("unexpected request body: %+v, %v", body, err)
		} else if exclusions := body.Ads[0].Creative.ASINExclusions; exclusions == nil || len(*exclusions) != 0 {
			t.Errorf("asinExclusions must be present as an empty array")
		}
		w.Header().Set("Content-Type", collectionMediaType)
		w.WriteHeader(http.StatusMultiStatus)
		_, _ = w.Write([]byte(`{"creatives":{"success":[{"adId":"123","creativeVersion":"2","index":0.0}]}}`))
	}))
	defer server.Close()

	client := NewAPIClient(&pkg.Configuration{Servers: pkg.ServerConfigurations{{URL: server.URL}}, HTTPClient: server.Client()})
	exclusions := []string{}
	result, _, err := client.AdCreativesAPI.UpdateSponsoredBrandsAutoCollectionAds(context.Background()).
		Body(UpdateSponsoredBrandsAutoCollectionAdsRequestContent{
			Ads: []UpdateAutoCollectionAd{{
				AdID: "123",
				Creative: CreateAutoCollectionCreative{
					BrandName:      "Example",
					ASINExclusions: &exclusions,
				},
			}},
		}).Execute()
	if err != nil || result == nil || result.Creatives == nil || len(result.Creatives.Success) != 1 || result.Creatives.Success[0].AdID != "123" {
		t.Fatalf("unexpected result: %+v, %v", result, err)
	}
}

func TestCollectionReturnsDocumentedErrorModel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", collectionMediaType)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":"INVALID_ARGUMENT","message":"Ad list is required"}`))
	}))
	defer server.Close()

	cfg := &pkg.Configuration{Servers: pkg.ServerConfigurations{{URL: server.URL}}, HTTPClient: server.Client()}
	_, response, err := NewAPIClient(cfg).AdsAPI.CreateSponsoredBrandsManualCollectionAds(context.Background()).
		Body(CreateSponsoredBrandsManualCollectionAdsRequestContent{}).Execute()
	var apiErr *GenericOpenAPIError
	if response == nil || response.StatusCode != http.StatusBadRequest || !errors.As(err, &apiErr) {
		t.Fatalf("unexpected HTTP error: %v, %v", response, err)
	}
	model, ok := apiErr.Model().(*InvalidArgumentExceptionResponseContent)
	if !ok || model.Code != INVALIDARGUMENTERRORCODE_INVALID_ARGUMENT {
		t.Fatalf("unexpected collection error model: %+v", apiErr.Model())
	}
}
