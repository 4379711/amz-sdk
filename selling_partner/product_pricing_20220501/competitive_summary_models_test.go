package product_pricing_20220501

import (
	"testing"

	"github.com/bytedance/sonic"
)

func TestCompetitiveSummarySimilarItems(t *testing.T) {
	var response CompetitiveSummaryResponseBody
	if err := sonic.UnmarshalString(`{"similarItems":[{"items":[{"asin":"B000000001"}]}]}`, &response); err != nil {
		t.Fatal(err)
	}
	if len(response.SimilarItems) != 1 || len(response.SimilarItems[0].Items) != 1 || response.SimilarItems[0].Items[0].Asin != "B000000001" {
		t.Fatalf("unexpected similar items: %+v", response.SimilarItems)
	}
	if value, err := NewCompetitiveSummaryIncludedDataFromValue("similarItems"); err != nil || *value != COMPETITIVESUMMARYINCLUDEDDATA_SIMILAR_ITEMS {
		t.Fatalf("includedData similarItems = %v, %v", value, err)
	}
}

func TestOfferPromotion(t *testing.T) {
	var offer Offer
	const raw = `{"promotions":[{"promotionType":"BASKET_BUILDING","promotionSavings":{"discount":{"type":"PERCENTAGE_OFF","percentOff":5.5}},"purchaseRequirements":{"condition":{"quantityThreshold":{"type":"AT_LEAST","quantity":2}}}}]}`
	if err := sonic.UnmarshalString(raw, &offer); err != nil {
		t.Fatal(err)
	}
	if len(offer.Promotions) != 1 {
		t.Fatalf("unexpected promotions: %+v", offer.Promotions)
	}
	promotion := offer.Promotions[0]
	discount := promotion.PromotionSavings.GetDiscount()
	if promotion.PromotionType != "BASKET_BUILDING" ||
		promotion.GetPurchaseRequirements().Condition.QuantityThreshold.Quantity != 2 ||
		discount.GetPercentOff() != 5.5 {
		t.Fatalf("unexpected promotion: %+v", promotion)
	}
}
