package product_pricing_v0

import (
	"strings"
	"testing"

	"github.com/bytedance/sonic"
)

func TestGetOffersResultMarketplaceId(t *testing.T) {
	for _, field := range []string{"marketplaceId", "MarketplaceId", "MarketplaceID"} {
		t.Run(field, func(t *testing.T) {
			var result GetOffersResult
			if err := sonic.UnmarshalString(`{"`+field+`":"marketplace-1"}`, &result); err != nil || result.MarketplaceID != "marketplace-1" {
				t.Fatalf("marketplace ID = %q, %v", result.MarketplaceID, err)
			}
			encoded, err := sonic.MarshalString(result)
			if err != nil || !strings.Contains(encoded, `"marketplaceId":"marketplace-1"`) {
				t.Fatalf("unexpected JSON: %s, %v", encoded, err)
			}
			fields, err := result.ToMap()
			if err != nil || fields["marketplaceId"] != "marketplace-1" {
				t.Fatalf("unexpected fields: %v, %v", fields, err)
			}
		})
	}
}
