package orders_20260101

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/4379711/amz-sdk/pkg"
)

func TestGetOrderReadsCurrentFulfillmentAndCancellationDetails(t *testing.T) {
	const payload = `{
		"order": {
			"fulfillment": {
				"fulfillmentStatus": "UNSHIPPED",
				"labelPrintingWindow": {"earliestDateTime": "2026-01-05T09:00:00Z"},
				"promiseCalculationInputs": {
					"transitTime": {"details": {"carrier": "Correios", "shippingService": "SEDEX"}, "dataSource": "AMAZON_AUTOMATED"}
				}
			},
			"orderItems": [{
				"associatedOrderItems": [{"asin": "B000000001", "purchasePrice": {"amount": "29.99", "currencyCode": "USD"}}],
				"cancellation": {"cancellationExecution": {"cancelledBy": "MERCHANT", "cancelReason": "Inventory unavailable"}}
			}]
		}
	}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/orders/2026-01-01/orders/123-1234567-1234567" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if included := r.URL.Query().Get("includedData"); included != "FULFILLMENT,CANCELLATION" {
			t.Errorf("includedData = %q", included)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, payload)
	}))
	t.Cleanup(server.Close)
	client := NewAPIClient(&pkg.Configuration{
		Servers:    pkg.ServerConfigurations{{URL: server.URL}},
		HTTPClient: server.Client(),
	})

	result, _, err := client.OrdersAPI.GetOrder(t.Context(), "123-1234567-1234567").
		IncludedData([]string{"FULFILLMENT", "CANCELLATION"}).Execute()
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || result.Order.Fulfillment == nil || len(result.Order.OrderItems) != 1 {
		t.Fatalf("unexpected order: %+v", result)
	}
	fulfillment := result.Order.Fulfillment
	if fulfillment.LabelPrintingWindow == nil || fulfillment.LabelPrintingWindow.EarliestDateTime == nil {
		t.Fatal("missing label printing window")
	}
	promise := fulfillment.PromiseCalculationInputs
	if promise == nil || promise.TransitTime == nil || promise.TransitTime.Details == nil ||
		promise.TransitTime.Details.ShippingService == nil || *promise.TransitTime.Details.ShippingService != "SEDEX" {
		t.Fatalf("unexpected transit time inputs: %+v", promise)
	}
	item := result.Order.OrderItems[0]
	if len(item.AssociatedOrderItems) != 1 || item.AssociatedOrderItems[0].PurchasePrice == nil ||
		item.AssociatedOrderItems[0].PurchasePrice.Amount != "29.99" || item.AssociatedOrderItems[0].Asin == nil {
		t.Fatalf("unexpected associated item: %+v", item.AssociatedOrderItems)
	}
	if item.Cancellation == nil || item.Cancellation.CancellationExecution == nil ||
		item.Cancellation.CancellationExecution.CancelledBy == nil || *item.Cancellation.CancellationExecution.CancelledBy != "MERCHANT" {
		t.Fatalf("unexpected cancellation: %+v", item.Cancellation)
	}
}
