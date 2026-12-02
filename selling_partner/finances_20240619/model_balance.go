package finances_20240619

import "time"

// Balance contains an account balance and any balances that contribute to it.
type Balance struct {
	PartnerMetadata *PartnerMetadata `json:"partnerMetadata,omitempty"`
	// BalanceType can be AVAILABLE, RESERVED, ACCOUNT_LEVEL_RESERVE, DEFERRED, or TOTAL.
	BalanceType *string   `json:"balanceType,omitempty"`
	Amount      *Currency `json:"amount,omitempty"`
	Balances    []Balance `json:"balances,omitempty"`
	// AsOfDate is the date of a historical balance.
	AsOfDate *string `json:"asOfDate,omitempty"`
	// LastUpdatedTime is provided for current balances.
	LastUpdatedTime *time.Time `json:"lastUpdatedTime,omitempty"`
}
