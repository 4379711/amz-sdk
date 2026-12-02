package finances_20240619

import "github.com/bytedance/sonic"

// SummaryResponse is a page of financial summaries.
type SummaryResponse struct {
	Summaries []Summary `json:"summaries,omitempty"`
	NextToken *string   `json:"nextToken,omitempty"`
}

// UnmarshalJSON accepts the production payload envelope and the documented top-level form.
func (r *SummaryResponse) UnmarshalJSON(data []byte) error {
	type page SummaryResponse
	var decoded struct {
		page
		Payload page `json:"payload"`
	}
	if err := sonic.Unmarshal(data, &decoded); err != nil {
		return err
	}
	if decoded.Payload.Summaries != nil {
		decoded.Summaries = decoded.Payload.Summaries
	}
	if decoded.Payload.NextToken != nil {
		decoded.NextToken = decoded.Payload.NextToken
	}
	*r = SummaryResponse(decoded.page)
	return nil
}
