package fulfillment_outbound_20260704

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/4379711/amz-sdk/pkg"
)

func TestCreateOrderResults(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"synchronous", http.StatusOK, `{"order":{"orderId":"order-1","status":"NEW_STATUS","futureField":true}}`},
		{"asynchronous", http.StatusAccepted, `{"orderId":"order-1","status":"PROCESSING"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/fulfillment/outbound/2026-07-04/orders" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				if got := r.Header.Get("x-amzn-fulfillment-service-id"); got != "service-1" {
					t.Errorf("service header = %q", got)
				}
				if got := r.Header.Get("Content-Type"); got != "application/json" {
					t.Errorf("content type = %q", got)
				}
				if _, err := time.Parse("20060102T150405Z", r.Header.Get("X-Amz-Date")); err != nil {
					t.Errorf("invalid X-Amz-Date: %v", err)
				}
				if got := r.UserAgent(); got != "amz-sdk/dev (Language=Go)" {
					t.Errorf("default User-Agent = %q", got)
				}
				var body CreateOrderRequest
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.OrderId != "order-1" {
					t.Errorf("unexpected request body: %+v, %v", body, err)
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			client := NewAPIClient(&pkg.Configuration{Servers: pkg.ServerConfigurations{{URL: server.URL}}})
			result, response, err := client.FulfillmentOutboundAPI.CreateOrder(nil).
				FulfillmentServiceId("service-1").
				Body(CreateOrderRequest{OrderId: "order-1"}).
				Execute()
			if err != nil || response.StatusCode != tc.status {
				t.Fatalf("unexpected response: %+v, %v", response, err)
			}
			if tc.status == http.StatusAccepted {
				if result.Order != nil || result.Accepted == nil || result.Accepted.OrderId != "order-1" {
					t.Fatalf("incorrect accepted response: %+v", result)
				}
				return
			}
			if result.Accepted != nil || result.Order == nil || result.Order.Order.GetStatus() != "NEW_STATUS" {
				t.Fatalf("incorrect synchronous response: %+v", result)
			}
		})
	}
}

func TestSandboxOperationsWithProductionDefault(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.EscapedPath() != "/fulfillment/outbound/2026-07-04/orders/order%2F1/status" {
			t.Errorf("unexpected sandbox request: %s %s", r.Method, r.URL.EscapedPath())
		}
		if r.UserAgent() != "MyApp/2 (Language=Go)" || r.Header.Get("X-Amz-Date") != "20261102T120000Z" {
			t.Errorf("caller-supplied headers were changed")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	cfg := &pkg.Configuration{
		Servers: pkg.ServerConfigurations{{URL: "https://sellingpartnerapi-na.amazon.com"}},
		OperationServers: map[string]pkg.ServerConfigurations{
			"FulfillmentOutboundAPIService.UpdateOrderStatus": {{URL: server.URL}},
		},
		DefaultHeader: map[string]string{
			"User-Agent": "MyApp/2 (Language=Go)",
			"X-Amz-Date": "20261102T120000Z",
		},
		HTTPClient: &http.Client{Transport: sandboxTestTransport{sandbox: server.Client().Transport}},
	}
	client := NewAPIClient(cfg)
	response, err := client.FulfillmentOutboundAPI.UpdateOrderStatus(nil, "order/1").
		Body(UpdateOrderStatusRequest{Status: "PROCESSING"}).
		Execute()
	if err != nil || response.StatusCode != http.StatusNoContent {
		t.Fatalf("sandbox response = %v, %v", response, err)
	}

	response, err = client.FulfillmentOutboundAPI.UpdatePackage(nil, "order-1", "package-1").
		Body(UpdatePackageRequest{}).
		Execute()
	if err == nil || !strings.Contains(err.Error(), "requires a Selling Partner API sandbox endpoint") || response != nil {
		t.Fatalf("expected production host to be rejected, got %v, %v", response, err)
	}
}

type sandboxTestTransport struct {
	sandbox http.RoundTripper
}

func (rt sandboxTestTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Scheme != "http" {
		return nil, fmt.Errorf("unexpected endpoint %s", request.URL.Host)
	}
	return rt.sandbox.RoundTrip(request)
}

func TestListOrdersRequest(t *testing.T) {
	updatedAfter := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/fulfillment/outbound/2026-07-04/orders" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		query := r.URL.Query()
		if query.Get("updatedAfter") != "2026-11-01T12:00:00Z" || query.Get("pageToken") != "token+1" || query.Get("shipments") != "INCLUDE" {
			t.Errorf("unexpected query %v", query)
		}
		fmt.Fprint(w, `{"orders":[{"orderId":"order-1"}]}`)
	}))
	defer server.Close()
	client := NewAPIClient(&pkg.Configuration{Servers: pkg.ServerConfigurations{{URL: server.URL}}})
	result, _, err := client.FulfillmentOutboundAPI.ListOrders(nil).
		UpdatedAfter(updatedAfter).
		PageToken("token+1").
		Shipments("INCLUDE").
		Execute()
	if err != nil || len(result.Orders) != 1 || result.Orders[0].OrderId != "order-1" {
		t.Fatalf("unexpected result: %+v, %v", result, err)
	}
}
