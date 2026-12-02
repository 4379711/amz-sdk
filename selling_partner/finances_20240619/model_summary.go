package finances_20240619

// Summary contains net proceeds and the charges that contribute to them.
type Summary struct {
	PartnerMetadata    *PartnerMetadata    `json:"partnerMetadata,omitempty"`
	NetProceeds        *Currency           `json:"netProceeds,omitempty"`
	RelatedIdentifiers []RelatedIdentifier `json:"relatedIdentifiers,omitempty"`
	Breakdowns         []Breakdown         `json:"breakdowns,omitempty"`
	PeriodStart        *string             `json:"periodStart,omitempty"`
	PeriodEnd          *string             `json:"periodEnd,omitempty"`
}
