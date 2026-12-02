package finances_20240619

import "github.com/bytedance/sonic"

// ListBalancesResponse is a page of account balances.
type ListBalancesResponse struct {
	Balances  []Balance `json:"balances,omitempty"`
	NextToken *string   `json:"nextToken,omitempty"`
}

// UnmarshalJSON accepts the production payload envelope and the documented top-level form.
func (r *ListBalancesResponse) UnmarshalJSON(data []byte) error {
	type page ListBalancesResponse
	var decoded struct {
		page
		Payload page `json:"payload"`
	}
	if err := sonic.Unmarshal(data, &decoded); err != nil {
		return err
	}
	if decoded.Payload.Balances != nil {
		decoded.Balances = decoded.Payload.Balances
	}
	if decoded.Payload.NextToken != nil {
		decoded.NextToken = decoded.Payload.NextToken
	}
	*r = ListBalancesResponse(decoded.page)
	return nil
}
