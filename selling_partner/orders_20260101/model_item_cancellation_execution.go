package orders_20260101

// ItemCancellationExecution identifies who cancelled the item and why.
type ItemCancellationExecution struct {
	CancelledBy  *string `json:"cancelledBy,omitempty"`
	CancelReason *string `json:"cancelReason,omitempty"`
}
