package tracking_20260130

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/4379711/amz-sdk/pkg"
	"github.com/4379711/amz-sdk/selling_partner/auth"
)

type testTransport func(*http.Request) (*http.Response, error)

var trackingTestID atomic.Uint64

func (f testTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestGetShipmentTrackingGrantless(t *testing.T) {
	var tokenCalls, apiCalls atomic.Int32
	clientID := fmt.Sprintf("%s-%d", t.Name(), trackingTestID.Add(1))
	defaultClient := pkg.DefaultClient
	defaultTransport := pkg.SharedTransport
	t.Cleanup(func() {
		pkg.DefaultClient = defaultClient
		pkg.SharedTransport = defaultTransport
	})
	pkg.DefaultClient = &http.Client{Transport: testTransport(func(r *http.Request) (*http.Response, error) {
		call := tokenCalls.Add(1)
		defer r.Body.Close()
		if err := r.ParseForm(); err != nil {
			return nil, err
		}
		form := r.PostForm
		if form.Get("grant_type") != "client_credentials" ||
			form.Get("scope") != "sellingpartnerapi::shipments:track" ||
			form.Get("client_id") != clientID || form.Has("refresh_token") {
			return nil, fmt.Errorf("unexpected grantless token request")
		}
		return testResponse(fmt.Sprintf(`{"access_token":"tracking-token-%d","expires_in":3600}`, call)), nil
	})}
	pkg.SharedTransport = &http.Transport{}
	pkg.SharedTransport.RegisterProtocol("https", testTransport(func(r *http.Request) (*http.Response, error) {
		if got := r.Header.Get("Accept-Language"); got != "en-US" {
			t.Errorf("Accept-Language = %q", got)
		}
		query := r.URL.Query()
		if r.Method != http.MethodGet ||
			r.URL.Path != "/tracking/2026-01-30/shipments/track" ||
			query.Get("carrierTracking.trackingNumber") != "123+A" ||
			query.Get("carrierTracking.carrierCode") != "UPS" {
			t.Errorf("unexpected tracking request: %s %s", r.Method, r.URL)
		}
		if apiCalls.Add(1) == 1 {
			response := testResponse(`{"errors":[{"code":"INVALID_AUTHENTICATION_TOKEN","message":"Authentication token is missing or invalid."}]}`)
			response.Status = "401 Unauthorized"
			response.StatusCode = http.StatusUnauthorized
			return response, nil
		}
		if got := r.Header.Get("x-amz-access-token"); got != "tracking-token-2" {
			t.Errorf("tracking access token = %q", got)
		}
		return testResponse(`{"trackingDetail":{"identifier":{"carrierTracking":{"trackingNumber":"123+A"}},"futureField":true}}`), nil
	}))
	cfg := pkg.NewConfiguration(&auth.SpAuth{
		App:    &auth.App{ClientID: clientID, ClientSecret: "test-secret"},
		Seller: &auth.Seller{CountryCode: "US"},
	})
	client := NewAPIClient(cfg)
	request := client.TrackingAPI.GetShipmentTracking(context.Background()).
		CarrierTrackingTrackingNumber("123+A").
		CarrierTrackingCarrierCode("UPS").
		AcceptLanguage("en-US")
	for range 2 {
		result, _, err := request.Execute()
		if err != nil || result.TrackingDetail.Identifier.GetCarrierTracking().TrackingNumber != "123+A" {
			t.Fatalf("unexpected result: %+v, %v", result, err)
		}
	}
	if tokenCalls.Load() != 2 || apiCalls.Load() != 3 {
		t.Fatalf("token requests = %d, tracking requests = %d", tokenCalls.Load(), apiCalls.Load())
	}
}

func TestGetShipmentTrackingRejectsMultipleIdentifiers(t *testing.T) {
	client := NewAPIClient(&pkg.Configuration{})
	_, response, err := client.TrackingAPI.GetShipmentTracking(nil).
		Id("shipment-1").
		Aftn("AFTN123").
		Execute()
	if err == nil || response != nil {
		t.Fatalf("expected request validation error, got %v, %v", response, err)
	}
}

func testResponse(raw string) *http.Response {
	return &http.Response{
		Status:     "200 OK",
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(raw)),
	}
}
