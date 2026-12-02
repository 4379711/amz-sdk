package orders_20260101

// PromiseCalculationInputs describes the inputs used to determine the promised delivery date.
type PromiseCalculationInputs struct {
	TransitTime *TransitTimeInput `json:"transitTime,omitempty"`
}

// TransitTimeInput identifies the shipping service and the source of the transit time estimate.
type TransitTimeInput struct {
	Details *TransitTimeInputDetails `json:"details,omitempty"`
	// DataSource can be AMAZON_AUTOMATED, SELLER_SET, or THIRD_PARTY_INTEGRATOR.
	DataSource *string `json:"dataSource,omitempty"`
}

// TransitTimeInputDetails identifies the carrier and shipping service used for the estimate.
type TransitTimeInputDetails struct {
	Carrier         *string `json:"carrier,omitempty"`
	ShippingService *string `json:"shippingService,omitempty"`
}
