package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdAuthHeadersForAdsV1(t *testing.T) {
	injector := &headerInjector{auth: &AdAuth{
		App:    &App{ClientID: "test-client"},
		Seller: &Seller{ProfileId: "test-profile"},
	}}
	for _, tc := range []struct {
		name           string
		path           string
		presetHeaders  bool
		clientID       string
		legacyClientID string
		scope          string
	}{
		{name: "legacy reporting", path: "/reporting/reports", legacyClientID: "test-client", scope: "test-profile"},
		{name: "legacy export through proxy", path: "/gateway/amazon/campaigns/export", presetHeaders: true, legacyClientID: "test-client", scope: "test-profile"},
		{name: "legacy ID containing encoded route", path: "/exports/id%2FadsApi%2Fv1%2Fcreate%2Freports", legacyClientID: "test-client", scope: "test-profile"},
		{name: "create report", path: "/adsApi/v1/create/reports", clientID: "test-client"},
		{name: "retrieve report through proxy", path: "/gateway/amazon/adsApi/v1/retrieve/reports", presetHeaders: true, clientID: "test-client"},
		{name: "delete report", path: "/adsApi/v1/delete/reports", presetHeaders: true, clientID: "test-client"},
		{name: "create stream subscription", path: "/adsApi/v1/create/streamSubscriptions", presetHeaders: true, clientID: "test-client"},
		{name: "retrieve stream subscription", path: "/adsApi/v1/retrieve/streamSubscriptions", presetHeaders: true, clientID: "test-client"},
		{name: "query stream subscriptions through proxy", path: "/gateway/amazon/adsApi/v1/query/streamSubscriptions", presetHeaders: true, clientID: "test-client"},
		{name: "delete stream subscription", path: "/adsApi/v1/delete/streamSubscriptions", presetHeaders: true, clientID: "test-client"},
		{name: "profile scoped v1 through proxy", path: "/gateway/amazon/adsApi/v1/query/campaigns", presetHeaders: true, clientID: "test-client", legacyClientID: "stale-client", scope: "test-profile"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, tc.path, nil)
			if tc.presetHeaders {
				request.Header.Set("Amazon-Advertising-API-ClientId", "stale-client")
				request.Header.Set("Amazon-Advertising-API-Scope", "stale-profile")
			}
			injector.setAuthHeaders(request, "test-token")
			if request.Header.Get("Amazon-Ads-ClientId") != tc.clientID ||
				request.Header.Get("Amazon-Advertising-API-ClientId") != tc.legacyClientID ||
				request.Header.Get("Authorization") != "Bearer test-token" ||
				request.Header.Get("Amazon-Advertising-API-Scope") != tc.scope {
				t.Fatalf("unexpected headers: %v", request.Header)
			}
		})
	}
}
