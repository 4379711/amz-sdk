package product_pricing_20220501

import (
	"github.com/bytedance/sonic"
)

// checks if the Offer type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &Offer{}

// Offer The offer data of a product.
type Offer struct {
	// The seller identifier for the offer.
	SellerId  string    `json:"sellerId"`
	Condition Condition `json:"condition"`
	// The item subcondition of the offer.
	SubCondition    *string         `json:"subCondition,omitempty"`
	FulfillmentType FulfillmentType `json:"fulfillmentType"`
	ListingPrice    MoneyType       `json:"listingPrice"`
	// A list of shipping options associated with this offer
	ShippingOptions []ShippingOption `json:"shippingOptions,omitempty"`
	Points          *Points          `json:"points,omitempty"`
	PrimeDetails    *PrimeDetails    `json:"primeDetails,omitempty"`
	// Live promotions applicable to the offer.
	Promotions []Promotion `json:"promotions,omitempty"`
}

type _Offer Offer

// NewOffer instantiates a new Offer object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewOffer(sellerId string, condition Condition, fulfillmentType FulfillmentType, listingPrice MoneyType) *Offer {
	this := Offer{}
	this.SellerId = sellerId
	this.Condition = condition
	this.FulfillmentType = fulfillmentType
	this.ListingPrice = listingPrice
	return &this
}

// NewOfferWithDefaults instantiates a new Offer object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewOfferWithDefaults() *Offer {
	this := Offer{}
	return &this
}

// GetSellerId returns the SellerId field value
func (o *Offer) GetSellerId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.SellerId
}

// GetSellerIdOk returns a tuple with the SellerId field value
// and a boolean to check if the value has been set.
func (o *Offer) GetSellerIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SellerId, true
}

// SetSellerId sets field value
func (o *Offer) SetSellerId(v string) {
	o.SellerId = v
}

// GetCondition returns the Condition field value
func (o *Offer) GetCondition() Condition {
	if o == nil {
		var ret Condition
		return ret
	}

	return o.Condition
}

// GetConditionOk returns a tuple with the Condition field value
// and a boolean to check if the value has been set.
func (o *Offer) GetConditionOk() (*Condition, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Condition, true
}

// SetCondition sets field value
func (o *Offer) SetCondition(v Condition) {
	o.Condition = v
}

// GetSubCondition returns the SubCondition field value if set, zero value otherwise.
func (o *Offer) GetSubCondition() string {
	if o == nil || IsNil(o.SubCondition) {
		var ret string
		return ret
	}
	return *o.SubCondition
}

// GetSubConditionOk returns a tuple with the SubCondition field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Offer) GetSubConditionOk() (*string, bool) {
	if o == nil || IsNil(o.SubCondition) {
		return nil, false
	}
	return o.SubCondition, true
}

// HasSubCondition returns a boolean if a field has been set.
func (o *Offer) HasSubCondition() bool {
	if o != nil && !IsNil(o.SubCondition) {
		return true
	}

	return false
}

// SetSubCondition gets a reference to the given string and assigns it to the SubCondition field.
func (o *Offer) SetSubCondition(v string) {
	o.SubCondition = &v
}

// GetFulfillmentType returns the FulfillmentType field value
func (o *Offer) GetFulfillmentType() FulfillmentType {
	if o == nil {
		var ret FulfillmentType
		return ret
	}

	return o.FulfillmentType
}

// GetFulfillmentTypeOk returns a tuple with the FulfillmentType field value
// and a boolean to check if the value has been set.
func (o *Offer) GetFulfillmentTypeOk() (*FulfillmentType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FulfillmentType, true
}

// SetFulfillmentType sets field value
func (o *Offer) SetFulfillmentType(v FulfillmentType) {
	o.FulfillmentType = v
}

// GetListingPrice returns the ListingPrice field value
func (o *Offer) GetListingPrice() MoneyType {
	if o == nil {
		var ret MoneyType
		return ret
	}

	return o.ListingPrice
}

// GetListingPriceOk returns a tuple with the ListingPrice field value
// and a boolean to check if the value has been set.
func (o *Offer) GetListingPriceOk() (*MoneyType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ListingPrice, true
}

// SetListingPrice sets field value
func (o *Offer) SetListingPrice(v MoneyType) {
	o.ListingPrice = v
}

// GetShippingOptions returns the ShippingOptions field value if set, zero value otherwise.
func (o *Offer) GetShippingOptions() []ShippingOption {
	if o == nil || IsNil(o.ShippingOptions) {
		var ret []ShippingOption
		return ret
	}
	return o.ShippingOptions
}

// GetShippingOptionsOk returns a tuple with the ShippingOptions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Offer) GetShippingOptionsOk() ([]ShippingOption, bool) {
	if o == nil || IsNil(o.ShippingOptions) {
		return nil, false
	}
	return o.ShippingOptions, true
}

// HasShippingOptions returns a boolean if a field has been set.
func (o *Offer) HasShippingOptions() bool {
	if o != nil && !IsNil(o.ShippingOptions) {
		return true
	}

	return false
}

// SetShippingOptions gets a reference to the given []ShippingOption and assigns it to the ShippingOptions field.
func (o *Offer) SetShippingOptions(v []ShippingOption) {
	o.ShippingOptions = v
}

// GetPoints returns the Points field value if set, zero value otherwise.
func (o *Offer) GetPoints() Points {
	if o == nil || IsNil(o.Points) {
		var ret Points
		return ret
	}
	return *o.Points
}

// GetPointsOk returns a tuple with the Points field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Offer) GetPointsOk() (*Points, bool) {
	if o == nil || IsNil(o.Points) {
		return nil, false
	}
	return o.Points, true
}

// HasPoints returns a boolean if a field has been set.
func (o *Offer) HasPoints() bool {
	if o != nil && !IsNil(o.Points) {
		return true
	}

	return false
}

// SetPoints gets a reference to the given Points and assigns it to the Points field.
func (o *Offer) SetPoints(v Points) {
	o.Points = &v
}

// GetPrimeDetails returns the PrimeDetails field value if set, zero value otherwise.
func (o *Offer) GetPrimeDetails() PrimeDetails {
	if o == nil || IsNil(o.PrimeDetails) {
		var ret PrimeDetails
		return ret
	}
	return *o.PrimeDetails
}

// GetPrimeDetailsOk returns a tuple with the PrimeDetails field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Offer) GetPrimeDetailsOk() (*PrimeDetails, bool) {
	if o == nil || IsNil(o.PrimeDetails) {
		return nil, false
	}
	return o.PrimeDetails, true
}

// HasPrimeDetails returns a boolean if a field has been set.
func (o *Offer) HasPrimeDetails() bool {
	if o != nil && !IsNil(o.PrimeDetails) {
		return true
	}

	return false
}

// SetPrimeDetails gets a reference to the given PrimeDetails and assigns it to the PrimeDetails field.
func (o *Offer) SetPrimeDetails(v PrimeDetails) {
	o.PrimeDetails = &v
}

// GetPromotions returns the Promotions field value if set, zero value otherwise.
func (o *Offer) GetPromotions() []Promotion {
	if o == nil || o.Promotions == nil {
		return nil
	}
	return o.Promotions
}

// GetPromotionsOk returns the Promotions field value and whether it is set.
func (o *Offer) GetPromotionsOk() ([]Promotion, bool) {
	if o == nil || o.Promotions == nil {
		return nil, false
	}
	return o.Promotions, true
}

// HasPromotions reports whether Promotions is set.
func (o *Offer) HasPromotions() bool {
	return o != nil && o.Promotions != nil
}

// SetPromotions sets the Promotions field value.
func (o *Offer) SetPromotions(v []Promotion) {
	o.Promotions = v
}

func (o Offer) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["sellerId"] = o.SellerId
	toSerialize["condition"] = o.Condition
	if !IsNil(o.SubCondition) {
		toSerialize["subCondition"] = o.SubCondition
	}
	toSerialize["fulfillmentType"] = o.FulfillmentType
	toSerialize["listingPrice"] = o.ListingPrice
	if !IsNil(o.ShippingOptions) {
		toSerialize["shippingOptions"] = o.ShippingOptions
	}
	if !IsNil(o.Points) {
		toSerialize["points"] = o.Points
	}
	if !IsNil(o.PrimeDetails) {
		toSerialize["primeDetails"] = o.PrimeDetails
	}
	if o.Promotions != nil {
		toSerialize["promotions"] = o.Promotions
	}
	return toSerialize, nil
}

type NullableOffer struct {
	value *Offer
	isSet bool
}

func (v NullableOffer) Get() *Offer {
	return v.value
}

func (v *NullableOffer) Set(val *Offer) {
	v.value = val
	v.isSet = true
}

func (v NullableOffer) IsSet() bool {
	return v.isSet
}

func (v *NullableOffer) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableOffer(val *Offer) *NullableOffer {
	return &NullableOffer{value: val, isSet: true}
}

func (v NullableOffer) MarshalJSON() ([]byte, error) {
	return sonic.Marshal(v.value)
}

func (v *NullableOffer) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return sonic.Unmarshal(src, &v.value)
}
