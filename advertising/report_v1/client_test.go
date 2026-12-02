package report_v1

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/4379711/amz-sdk/pkg"
)

func TestReports(t *testing.T) {
	const completedReport = `{"success":[{"index":0,"report":{"reportId":"report-id","status":"COMPLETED","completedReportParts":[{"sizeInBytes":4294967296,"url":"https://example.test/report.gz","urlExpirationDateTime":"2026-12-02T12:00:00Z"}],"warnings":[{"field":"metric.sales","warningCodes":["PENDING_DEPRECATION","NEW_WARNING"]}]}}],"error":null}`
	want := map[string]string{
		"/adsApi/v1/create/reports": `{
			"accessRequestedAccounts":[{"managerAccountId":"manager-id"}],
			"reports":[{
				"format":"PARTITIONED_GZIP_JSON",
				"periods":[{"datePeriod":{"startDate":"2026-12-01","endDate":"2026-12-02"}}],
				"query":{"fields":["date.value","campaign.id","metric.sales"],"filter":{"and":{"filters":[{"on":{"comparisonOperator":"EQUALS","field":"campaign.id","not":false,"values":["42"]}}]}}}
			}]
		}`,
		"/adsApi/v1/retrieve/reports": `{"reportIds":["report-id"]}`,
		"/adsApi/v1/delete/reports":   `{"reportIds":["report-id"]}`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expected, ok := want[r.URL.Path]
		if r.Method != http.MethodPost || !ok {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Accept") != "application/json" ||
			r.Header.Get("Authorization") != "Bearer test-token" || r.Header.Get("Amazon-Ads-ClientId") != "test-client" {
			t.Errorf("unexpected request headers: %v", r.Header)
		}
		var gotJSON, wantJSON any
		if err := json.NewDecoder(r.Body).Decode(&gotJSON); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if err := json.Unmarshal([]byte(expected), &wantJSON); err != nil || !reflect.DeepEqual(gotJSON, wantJSON) {
			t.Errorf("unexpected request at %s: got %v, want %v, error %v", r.URL.Path, gotJSON, wantJSON, err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMultiStatus)
		_, _ = io.WriteString(w, completedReport)
	}))
	t.Cleanup(server.Close)

	cfg := &pkg.Configuration{
		Servers: pkg.ServerConfigurations{{URL: server.URL + "/"}},
		DefaultHeader: map[string]string{
			"Amazon-Ads-ClientId": "test-client",
			"Authorization":       "Bearer test-token",
		},
		HTTPClient: server.Client(),
	}
	service := NewAPIClient(cfg).ReportsAPI
	ctx := context.Background()
	if _, _, err := service.CreateReport(ctx).Execute(); err == nil {
		t.Fatal("missing create body must return an error")
	}

	created, response, err := service.CreateReport(ctx).CreateReportRequest(CreateReportRequest{
		AccessRequestedAccounts: []ReportCreateAccessRequestedAccountItem{{ManagerAccountId: "manager-id"}},
		Reports: []ReportCreate{{
			Format:  ReportFormatPartitionedGzipJSON,
			Periods: []CreateReportPeriod{{DatePeriod: CreateDatePeriod{StartDate: "2026-12-01", EndDate: "2026-12-02"}}},
			Query: CreateReportingQuery{
				Fields: []string{"date.value", "campaign.id", "metric.sales"},
				Filter: &CreateFilter{And: &CreateCompositePredicate{Filters: []CreateFilter{
					{On: &CreateComparisonPredicate{ComparisonOperator: ComparisonOperatorEquals, Field: "campaign.id", Values: []string{"42"}}},
				}}},
			},
		}},
	}).Execute()
	if err != nil || response.StatusCode != http.StatusMultiStatus || len(created.Success) != 1 {
		t.Fatalf("create result: %v %v %v", created, response, err)
	}
	report := created.Success[0].Report
	if report.ReportId != "report-id" || len(report.CompletedReportParts) != 1 ||
		report.CompletedReportParts[0].SizeInBytes != 4294967296 ||
		len(report.Warnings) != 1 || !reflect.DeepEqual(report.Warnings[0].WarningCodes, []ReportWarningCode{ReportWarningCodePendingDeprecation, "NEW_WARNING"}) {
		t.Fatalf("unexpected report: %+v", report)
	}
	retrieved, _, err := service.RetrieveReport(ctx).RetrieveReportRequest(RetrieveReportRequest{ReportIds: []string{report.ReportId}}).Execute()
	if err != nil || len(retrieved.Success) != 1 || retrieved.Success[0].Report.Status != ReportStatusCompleted {
		t.Fatalf("retrieve result: %v %v", retrieved, err)
	}
	deleted, _, err := service.DeleteReport(ctx).DeleteReportRequest(DeleteReportRequest{ReportIds: []string{report.ReportId}}).Execute()
	if err != nil || len(deleted.Success) != 1 || deleted.Success[0].Report.ReportId != report.ReportId {
		t.Fatalf("delete result: %v %v", deleted, err)
	}
}

func TestReportsHTTPError(t *testing.T) {
	const body = `{"code":"400005","message":"unknown reporting field"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)

	cfg := &pkg.Configuration{
		Servers:    pkg.ServerConfigurations{{URL: "https://unused.test"}},
		Scheme:     "http",
		Host:       strings.TrimPrefix(server.URL, "http://"),
		HTTPClient: server.Client(),
	}
	_, response, err := NewAPIClient(cfg).ReportsAPI.RetrieveReport(context.Background()).
		RetrieveReportRequest(RetrieveReportRequest{ReportIds: []string{"invalid"}}).Execute()
	var apiErr *GenericOpenAPIError
	if !errors.As(err, &apiErr) || string(apiErr.Body()) != body || response.StatusCode != http.StatusBadRequest {
		t.Fatalf("unexpected HTTP error: %v %v", response, err)
	}
	model, ok := apiErr.Model().(*ErrorResponse)
	if !ok || model.Code != "400005" {
		t.Fatalf("unexpected error model: %+v", apiErr.Model())
	}
	raw, err := io.ReadAll(response.Body)
	if err != nil || string(raw) != body {
		t.Fatalf("response body: %s %v", raw, err)
	}
}
