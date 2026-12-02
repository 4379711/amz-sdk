// Package ams_v2 implements subscription management for Amazon Marketing Stream v2.
// API contract: https://advertising.amazon.com/API/docs/en-us/api-spec-v1-streamsubscriptions
package ams_v2

import (
	"time"

	"github.com/bytedance/sonic"
)

type SubscriptionStatus string

const (
	SubscriptionStatusActive    SubscriptionStatus = "ACTIVE"
	SubscriptionStatusArchived  SubscriptionStatus = "ARCHIVED"
	SubscriptionStatusSuspended SubscriptionStatus = "SUSPENDED"
)

type ErrorCode string

const (
	ErrorCodeBadRequest      ErrorCode = "BAD_REQUEST"
	ErrorCodeConflict        ErrorCode = "CONFLICT"
	ErrorCodeForbidden       ErrorCode = "FORBIDDEN"
	ErrorCodeInternalError   ErrorCode = "INTERNAL_ERROR"
	ErrorCodeNotFound        ErrorCode = "NOT_FOUND"
	ErrorCodeTooManyRequests ErrorCode = "TOO_MANY_REQUESTS"
	ErrorCodeUnauthorized    ErrorCode = "UNAUTHORIZED"
)

type AccessRequestedAccount struct {
	AdvertiserAccountId string `json:"advertiserAccountId"`
}

type StreamSubscriptionCreateAccessRequestedAccountItem = AccessRequestedAccount
type StreamSubscriptionDeleteAccessRequestedAccountItem = AccessRequestedAccount
type StreamSubscriptionRetrieveAccessRequestedAccountItem = AccessRequestedAccount
type QueryStreamSubscriptionRequestAccessRequestedAccountItem = AccessRequestedAccount

type CreateStreamSubscriptionRequest struct {
	AccessRequestedAccounts []StreamSubscriptionCreateAccessRequestedAccountItem `json:"accessRequestedAccounts"`
	StreamSubscriptions     []StreamSubscriptionCreate                           `json:"streamSubscriptions"`
}

type RetrieveStreamSubscriptionRequest struct {
	AccessRequestedAccounts []StreamSubscriptionRetrieveAccessRequestedAccountItem `json:"accessRequestedAccounts"`
	StreamSubscriptionIds   []string                                               `json:"streamSubscriptionIds"`
}

type DeleteStreamSubscriptionRequest struct {
	AccessRequestedAccounts []StreamSubscriptionDeleteAccessRequestedAccountItem `json:"accessRequestedAccounts"`
	StreamSubscriptionIds   []string                                             `json:"streamSubscriptionIds"`
}

type QueryStreamSubscriptionRequest struct {
	AccessRequestedAccounts []QueryStreamSubscriptionRequestAccessRequestedAccountItem `json:"accessRequestedAccounts"`
	MaxResults              *int32                                                     `json:"maxResults,omitempty"`
	NextToken               string                                                     `json:"nextToken,omitempty"`
}

type StreamSubscriptionCreate struct {
	Configuration CreateStreamSubscriptionConfiguration `json:"configuration"`
	Destination   CreateStreamSubscriptionDestination   `json:"destination"`
}

type StreamSubscription struct {
	Configuration        StreamSubscriptionConfiguration `json:"configuration"`
	CreationDateTime     time.Time                       `json:"creationDateTime"`
	Destination          StreamSubscriptionDestination   `json:"destination"`
	LastUpdatedDateTime  time.Time                       `json:"lastUpdatedDateTime"`
	Status               SubscriptionStatus              `json:"status"`
	StreamSubscriptionId string                          `json:"streamSubscriptionId"`
}

type StreamSubscriptionConfiguration struct {
	Dataset StreamSubscriptionDatasetConfiguration `json:"dataset"`
}

type StreamSubscriptionDatasetConfiguration struct {
	DatasetId string `json:"datasetId"`
}

type StreamSubscriptionDestination struct {
	S3Destination S3Destination `json:"s3Destination"`
}

type S3Destination struct {
	BucketArn    string         `json:"bucketArn"`
	Notification SqsDestination `json:"notification"`
}

type SqsDestination struct {
	QueueArn string `json:"queueArn"`
}

type CreateStreamSubscriptionConfiguration = StreamSubscriptionConfiguration
type CreateStreamSubscriptionDatasetConfiguration = StreamSubscriptionDatasetConfiguration
type CreateStreamSubscriptionDestination = StreamSubscriptionDestination
type CreateS3Destination = S3Destination
type CreateSqsDestination = SqsDestination

// StreamSubscriptionMultiStatusResponse holds per-item results for HTTP 207.
type StreamSubscriptionMultiStatusResponse struct {
	Error   []ErrorsIndex                          `json:"error,omitempty"`
	Success []StreamSubscriptionMultiStatusSuccess `json:"success,omitempty"`
}

func (r *StreamSubscriptionMultiStatusResponse) UnmarshalJSON(data []byte) error {
	// The OpenAPI schema calls this field "error", while Stream's integration
	// guide uses "errors" in its per-item failure examples.
	type response StreamSubscriptionMultiStatusResponse
	var payload struct {
		response
		Errors []ErrorsIndex `json:"errors"`
	}
	if err := sonic.Unmarshal(data, &payload); err != nil {
		return err
	}
	if len(payload.response.Error) == 0 {
		payload.response.Error = payload.Errors
	}
	*r = StreamSubscriptionMultiStatusResponse(payload.response)
	return nil
}

type StreamSubscriptionMultiStatusSuccess struct {
	Index              int32              `json:"index"`
	StreamSubscription StreamSubscription `json:"streamSubscription"`
}

type StreamSubscriptionSuccessResponse struct {
	NextToken           string               `json:"nextToken,omitempty"`
	StreamSubscriptions []StreamSubscription `json:"streamSubscriptions,omitempty"`
}

type ErrorsIndex struct {
	Errors []Error `json:"errors"`
	Index  int32   `json:"index"`
}

type Error struct {
	Code          ErrorCode `json:"code"`
	FieldLocation string    `json:"fieldLocation,omitempty"`
	Message       string    `json:"message"`
}
