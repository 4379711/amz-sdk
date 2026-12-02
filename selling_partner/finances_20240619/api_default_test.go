package finances_20240619

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/4379711/amz-sdk/pkg"
)

func financeTestClient(t *testing.T, path string, query url.Values, payload string) *DefaultAPIService {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/finances/2024-06-19/"+path {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if actual := r.URL.Query(); !reflect.DeepEqual(actual, query) {
			t.Errorf("query = %v, want %v", actual, query)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, payload)
	}))
	t.Cleanup(server.Close)
	return NewAPIClient(&pkg.Configuration{
		Servers:    pkg.ServerConfigurations{{URL: server.URL}},
		HTTPClient: server.Client(),
	}).DefaultAPI
}

func TestListTransactionsFiltersByRelatedIdentifier(t *testing.T) {
	client := financeTestClient(t, "transactions", url.Values{
		"relatedIdentifierName":  {"ORDER_ID"},
		"relatedIdentifierValue": {"123-1234567-1234567"},
		"transactionStatus":      {"DEFERRED_RELEASED"},
		"nextToken":              {"page-token"},
	}, `{"payload":{"nextToken":"next-page","transactions":[{"transactionId":"tx-1"}]}}`)
	result, _, err := client.ListTransactions(t.Context()).
		RelatedIdentifierName("ORDER_ID").
		RelatedIdentifierValue("123-1234567-1234567").
		TransactionStatus("DEFERRED_RELEASED").
		NextToken("page-token").
		Execute()
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || result.Payload.GetNextToken() != "next-page" || len(result.Payload.Transactions) != 1 {
		t.Fatalf("unexpected page: %+v", result)
	}
}

func TestListTransactionsPreservesDateAndMarketplaceFilters(t *testing.T) {
	before := time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC)
	after := before.Add(-time.Hour)
	client := financeTestClient(t, "transactions", url.Values{
		"postedAfter":   {after.Format(time.RFC3339)},
		"postedBefore":  {before.Format(time.RFC3339)},
		"marketplaceId": {"marketplace-1"},
	}, `{"payload":{"transactions":[]}}`)
	if _, _, err := client.ListTransactions(t.Context()).
		PostedAfter(after).
		PostedBefore(before).
		MarketplaceId("marketplace-1").
		Execute(); err != nil {
		t.Fatal(err)
	}
}

func TestListBalancesReadsHistoricalAndNestedBalances(t *testing.T) {
	client := financeTestClient(t, "balances", url.Values{
		"marketplaceIds": {"marketplace-1,marketplace-2"},
		"balanceType":    {"TOTAL"},
		"accountType":    {"Standard Orders"},
		"asOfDate":       {"2026-01-05"},
		"nextToken":      {"page-token"},
	}, `{"balances":[{"asOfDate":"2026-01-05","amount":{"currencyCode":"USD","currencyAmount":15000},"balances":[{"balanceType":"AVAILABLE"}]}],"nextToken":"next-page"}`)
	result, _, err := client.ListBalances(t.Context()).
		MarketplaceIds([]string{"marketplace-1", "marketplace-2"}).
		BalanceType("TOTAL").
		AccountType("Standard Orders").
		AsOfDate("2026-01-05").
		NextToken("page-token").
		Execute()
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || result.NextToken == nil || *result.NextToken != "next-page" || len(result.Balances) != 1 {
		t.Fatalf("unexpected page: %+v", result)
	}
	balance := result.Balances[0]
	if balance.AsOfDate == nil || *balance.AsOfDate != "2026-01-05" || len(balance.Balances) != 1 {
		t.Fatalf("unexpected historical balance: %+v", balance)
	}
}

func TestListSummaryReadsSettlementSummary(t *testing.T) {
	client := financeTestClient(t, "summary", url.Values{
		"marketplaceIds":         {"marketplace-1"},
		"accountType":            {"Standard Orders"},
		"relatedIdentifierName":  {"SETTLEMENT_ID"},
		"relatedIdentifierValue": {"settlement-1"},
		"periodStart":            {"2026-01-05"},
		"periodEnd":              {"2026-01-06"},
		"nextToken":              {"page-token"},
	}, `{"summaries":[{"periodStart":"2026-01-05","periodEnd":"2026-01-06","relatedIdentifiers":[{"relatedIdentifierName":"SETTLEMENT_ID","relatedIdentifierValue":"settlement-1"}]}]}`)
	result, _, err := client.ListSummary(t.Context()).
		MarketplaceIds([]string{"marketplace-1"}).
		AccountType("Standard Orders").
		RelatedIdentifierName("SETTLEMENT_ID").
		RelatedIdentifierValue("settlement-1").
		PeriodStart("2026-01-05").
		PeriodEnd("2026-01-06").
		NextToken("page-token").
		Execute()
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || len(result.Summaries) != 1 {
		t.Fatalf("unexpected page: %+v", result)
	}
	summary := result.Summaries[0]
	if summary.PeriodStart == nil || *summary.PeriodStart != "2026-01-05" || len(summary.RelatedIdentifiers) != 1 {
		t.Fatalf("unexpected settlement summary: %+v", summary)
	}
}
