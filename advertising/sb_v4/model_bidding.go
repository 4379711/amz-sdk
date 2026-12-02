package sb_v4

import (
	"github.com/bytedance/sonic"
)

// checks if the Bidding type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &Bidding{}

// Bidding struct for Bidding
type Bidding struct {
	// Whether to use automatic placement level bid optimization. If set to true, Amazon will automatically set the right placement adjustment and the bidAdjustmentsByPlacement field is ignored. If set to false, the bidAdjustmentsByPlacement field will be used to adjust bid on different placements. If this field is changed from false to true, the bidAdjustmentsByPlacement field will be reset to null.
	BidOptimization *bool `json:"bidOptimization,omitempty"`
	// Shopper cohort based bid adjustments.
	ShopperCohortBidAdjustments []ShopperCohortBidAdjustment `json:"shopperCohortBidAdjustments,omitempty"`
	// Placement level bid adjustment. Note that this field can only be set when 'bidOptimization' is set to false.
	BidAdjustmentsByPlacement []BidAdjustmentByPlacement `json:"bidAdjustmentsByPlacement,omitempty"`
}

// NewBidding instantiates a new Bidding object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewBidding() *Bidding {
	this := Bidding{}
	return &this
}

// NewBiddingWithDefaults instantiates a new Bidding object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewBiddingWithDefaults() *Bidding {
	this := Bidding{}
	return &this
}

// GetBidOptimization returns the BidOptimization field value if set, zero value otherwise.
func (o *Bidding) GetBidOptimization() bool {
	if o == nil || IsNil(o.BidOptimization) {
		var ret bool
		return ret
	}
	return *o.BidOptimization
}

// GetBidOptimizationOk returns a tuple with the BidOptimization field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Bidding) GetBidOptimizationOk() (*bool, bool) {
	if o == nil || IsNil(o.BidOptimization) {
		return nil, false
	}
	return o.BidOptimization, true
}

// HasBidOptimization returns a boolean if a field has been set.
func (o *Bidding) HasBidOptimization() bool {
	if o != nil && !IsNil(o.BidOptimization) {
		return true
	}

	return false
}

// SetBidOptimization gets a reference to the given bool and assigns it to the BidOptimization field.
func (o *Bidding) SetBidOptimization(v bool) {
	o.BidOptimization = &v
}

// GetShopperCohortBidAdjustments returns the ShopperCohortBidAdjustments field value if set, zero value otherwise.
func (o *Bidding) GetShopperCohortBidAdjustments() []ShopperCohortBidAdjustment {
	if o == nil || IsNil(o.ShopperCohortBidAdjustments) {
		var ret []ShopperCohortBidAdjustment
		return ret
	}
	return o.ShopperCohortBidAdjustments
}

// GetShopperCohortBidAdjustmentsOk returns a tuple with the ShopperCohortBidAdjustments field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Bidding) GetShopperCohortBidAdjustmentsOk() ([]ShopperCohortBidAdjustment, bool) {
	if o == nil || IsNil(o.ShopperCohortBidAdjustments) {
		return nil, false
	}
	return o.ShopperCohortBidAdjustments, true
}

// HasShopperCohortBidAdjustments returns a boolean if a field has been set.
func (o *Bidding) HasShopperCohortBidAdjustments() bool {
	if o != nil && !IsNil(o.ShopperCohortBidAdjustments) {
		return true
	}

	return false
}

// SetShopperCohortBidAdjustments gets a reference to the given []ShopperCohortBidAdjustment and assigns it to the ShopperCohortBidAdjustments field.
func (o *Bidding) SetShopperCohortBidAdjustments(v []ShopperCohortBidAdjustment) {
	o.ShopperCohortBidAdjustments = v
}

// GetBidAdjustmentsByPlacement returns the BidAdjustmentsByPlacement field value if set, zero value otherwise.
func (o *Bidding) GetBidAdjustmentsByPlacement() []BidAdjustmentByPlacement {
	if o == nil || IsNil(o.BidAdjustmentsByPlacement) {
		var ret []BidAdjustmentByPlacement
		return ret
	}
	return o.BidAdjustmentsByPlacement
}

// GetBidAdjustmentsByPlacementOk returns a tuple with the BidAdjustmentsByPlacement field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Bidding) GetBidAdjustmentsByPlacementOk() ([]BidAdjustmentByPlacement, bool) {
	if o == nil || IsNil(o.BidAdjustmentsByPlacement) {
		return nil, false
	}
	return o.BidAdjustmentsByPlacement, true
}

// HasBidAdjustmentsByPlacement returns a boolean if a field has been set.
func (o *Bidding) HasBidAdjustmentsByPlacement() bool {
	if o != nil && !IsNil(o.BidAdjustmentsByPlacement) {
		return true
	}

	return false
}

// SetBidAdjustmentsByPlacement gets a reference to the given []BidAdjustmentByPlacement and assigns it to the BidAdjustmentsByPlacement field.
func (o *Bidding) SetBidAdjustmentsByPlacement(v []BidAdjustmentByPlacement) {
	o.BidAdjustmentsByPlacement = v
}

func (o Bidding) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.BidOptimization) {
		toSerialize["bidOptimization"] = o.BidOptimization
	}
	if !IsNil(o.ShopperCohortBidAdjustments) {
		toSerialize["shopperCohortBidAdjustments"] = o.ShopperCohortBidAdjustments
	}
	if !IsNil(o.BidAdjustmentsByPlacement) {
		toSerialize["bidAdjustmentsByPlacement"] = o.BidAdjustmentsByPlacement
	}
	return toSerialize, nil
}

type NullableBidding struct {
	value *Bidding
	isSet bool
}

func (v NullableBidding) Get() *Bidding {
	return v.value
}

func (v *NullableBidding) Set(val *Bidding) {
	v.value = val
	v.isSet = true
}

func (v NullableBidding) IsSet() bool {
	return v.isSet
}

func (v *NullableBidding) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableBidding(val *Bidding) *NullableBidding {
	return &NullableBidding{value: val, isSet: true}
}

func (v NullableBidding) MarshalJSON() ([]byte, error) {
	return sonic.Marshal(v.value)
}

func (v *NullableBidding) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return sonic.Unmarshal(src, &v.value)
}
