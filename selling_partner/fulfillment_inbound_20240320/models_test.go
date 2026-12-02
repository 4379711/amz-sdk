package fulfillment_inbound_20240320

import (
	"strings"
	"testing"

	"github.com/bytedance/sonic"
)

func TestInboundAddressDistrictOrCounty(t *testing.T) {
	var address Address
	if err := sonic.UnmarshalString(`{"countryCode":"TR","districtOrCounty":"Kadıköy"}`, &address); err != nil || address.GetDistrictOrCounty() != "Kadıköy" {
		t.Fatalf("unexpected address: %+v, %v", address, err)
	}
	var addressInput AddressInput
	addressInput.SetDistrictOrCounty("Kadıköy")
	encoded, err := sonic.MarshalString(addressInput)
	if err != nil || !strings.Contains(encoded, `"districtOrCounty":"Kadıköy"`) {
		t.Fatalf("unexpected address input: %s, %v", encoded, err)
	}
}

func TestDeliveryWindowDiscounts(t *testing.T) {
	var window DeliveryWindowOption
	if err := sonic.UnmarshalString(`{"availabilityType":"DISCOUNTED","discounts":[{}]}`, &window); err != nil ||
		window.AvailabilityType != "DISCOUNTED" || len(window.GetDiscounts()) != 1 {
		t.Fatalf("unexpected delivery window: %+v, %v", window, err)
	}
}

func TestPackingOptionReadsCurrentShippingRequirementsWithLegacyFieldPresent(t *testing.T) {
	const payload = `{
		"packingOptionId":"option-123",
		"supportedShippingConfigurations":[{"shippingMode":"GROUND_SMALL_PARCEL"}],
		"supportedConfigurations":[{
			"shippingRequirements":[{"solution":"AMAZON_PARTNERED_CARRIER","modes":["GROUND_SMALL_PARCEL"]}]
		}]
	}`
	var option PackingOption
	if err := sonic.UnmarshalString(payload, &option); err != nil {
		t.Fatal(err)
	}
	if len(option.SupportedConfigurations) != 1 {
		t.Fatalf("unexpected configurations: %+v", option.SupportedConfigurations)
	}
	requirements := option.SupportedConfigurations[0].ShippingRequirements
	if len(requirements) != 1 || requirements[0].Solution != "AMAZON_PARTNERED_CARRIER" {
		t.Fatalf("unexpected shipping requirements: %+v", requirements)
	}
	fields, err := option.ToMap()
	if err != nil {
		t.Fatal(err)
	}
	if _, legacy := fields["supportedShippingConfigurations"]; legacy {
		t.Fatal("packing option output contains the retired field")
	}
}
