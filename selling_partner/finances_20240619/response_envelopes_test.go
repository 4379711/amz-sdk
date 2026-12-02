package finances_20240619

import (
	"net/url"
	"testing"
)

func TestListBalancesReadsProductionPayload(t *testing.T) {
	client := financeTestClient(t, "balances", url.Values{},
		`{"payload":{"balances":[{"balanceType":"TOTAL","balances":[{"balanceType":"AVAILABLE"}]}],"nextToken":"nested-page"},"nextToken":"root-page"}`)
	result, response, err := client.ListBalances(t.Context()).Execute()
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if result == nil || len(result.Balances) != 1 || len(result.Balances[0].Balances) != 1 ||
		result.NextToken == nil || *result.NextToken != "nested-page" {
		t.Fatal("expected the nested balances and pagination token")
	}
}

func TestListSummaryReadsResponseEnvelopes(t *testing.T) {
	for _, tc := range []struct {
		name    string
		payload string
		want    string
	}{
		{"documented top-level token", `{"summaries":[{"periodStart":"2026-01-05"}],"nextToken":"root-page"}`, "root-page"},
		{"nested token", `{"payload":{"summaries":[{"periodStart":"2026-01-05"}],"nextToken":"nested-page"}}`, "nested-page"},
		{"root token fallback", `{"payload":{"summaries":[{"periodStart":"2026-01-05"}],"nextToken":null},"nextToken":"root-page"}`, "root-page"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := financeTestClient(t, "summary", url.Values{}, tc.payload)
			result, response, err := client.ListSummary(t.Context()).Execute()
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if result == nil || len(result.Summaries) != 1 ||
				result.Summaries[0].PeriodStart == nil || *result.Summaries[0].PeriodStart != "2026-01-05" ||
				result.NextToken == nil || *result.NextToken != tc.want {
				t.Fatal("expected the summary and pagination token")
			}
		})
	}
}
