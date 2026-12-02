package exports

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/4379711/amz-sdk/pkg"
)

func TestTargetExportAndStatus(t *testing.T) {
	const mediaType = "application/vnd.targetsexport.v1+json"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != mediaType || r.Header.Get("Content-Type") != mediaType {
			t.Errorf("unexpected media headers: %v", r.Header)
		}
		w.Header().Set("Content-Type", mediaType)
		switch r.Method {
		case http.MethodPost:
			if r.URL.Path != "/targets/export" {
				t.Errorf("unexpected creation path: %s", r.URL.Path)
			}
			var filter TargetExportFilter
			err := json.NewDecoder(r.Body).Decode(&filter)
			if err != nil || len(filter.AdProductFilter) != 1 || filter.AdProductFilter[0] != SponsoredProducts ||
				len(filter.NegativeFilter) != 1 || filter.NegativeFilter[0] {
				t.Errorf("unexpected request body: %+v, %v", filter, err)
			}
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"exportId":"target/one","status":"PROCESSING"}`))
		case http.MethodGet:
			if r.URL.EscapedPath() != "/exports/target%2Fone" {
				t.Errorf("unexpected status path: %s", r.URL.EscapedPath())
			}
			_, _ = w.Write([]byte(`{"exportId":"target/one","status":"COMPLETED","url":"https://example.invalid/file"}`))
		default:
			t.Errorf("unexpected method: %s", r.Method)
		}
	}))
	defer server.Close()

	cfg := &pkg.Configuration{Servers: pkg.ServerConfigurations{{URL: server.URL}}, HTTPClient: server.Client()}
	api := NewAPIClient(cfg).ExportsAPI
	created, _, err := api.TargetExport(context.Background()).Body(TargetExportFilter{
		ExportFilter:   ExportFilter{AdProductFilter: []AdProduct{SponsoredProducts}},
		NegativeFilter: []bool{false},
	}).Execute()
	if err != nil || created == nil || created.Status != ExportProcessing {
		t.Fatalf("unexpected creation result: %+v, %v", created, err)
	}
	completed, _, err := api.GetExport(context.Background(), created.ExportID, Targets).Execute()
	if err != nil || completed == nil || completed.Status != ExportCompleted || completed.URL == nil {
		t.Fatalf("unexpected status result: %+v, %v", completed, err)
	}
}

func TestGetExportPreservesStructuredError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotAcceptable)
		_, _ = w.Write([]byte(`{"errorCode":"NOT_ACCEPTABLE","message":"Export media type does not match"}`))
	}))
	defer server.Close()

	cfg := &pkg.Configuration{Servers: pkg.ServerConfigurations{{URL: server.URL}}, HTTPClient: server.Client()}
	_, response, err := NewAPIClient(cfg).ExportsAPI.GetExport(context.Background(), "exp-123", Ads).Execute()
	var apiErr *GenericOpenAPIError
	if response == nil || response.StatusCode != http.StatusNotAcceptable || !errors.As(err, &apiErr) {
		t.Fatalf("unexpected HTTP error: %v, %v", response, err)
	}
	model, ok := apiErr.Model().(*ErrorResponse)
	if !ok || model.ErrorCode != "NOT_ACCEPTABLE" {
		t.Fatalf("unexpected export error model: %+v", apiErr.Model())
	}
}
