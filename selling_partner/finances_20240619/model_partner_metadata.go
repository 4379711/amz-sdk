package finances_20240619

// PartnerMetadata identifies the seller and account associated with a balance or summary.
type PartnerMetadata struct {
	PartnerId     *string `json:"partnerId,omitempty"`
	AccountType   *string `json:"accountType,omitempty"`
	MarketplaceId *string `json:"marketplaceId,omitempty"`
}
