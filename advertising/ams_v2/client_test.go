package ams_v2

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/4379711/amz-sdk/pkg"
)

func TestStreamSubscriptions(t *testing.T) {
	const subscription = `{
		"streamSubscriptionId":"sub-id",
		"status":"ACTIVE",
		"configuration":{"dataset":{"datasetId":"ads-performance-v1"}},
		"destination":{"s3Destination":{"bucketArn":"arn:aws:s3:::data","notification":{"queueArn":"arn:aws:sqs:example"}}}
	}`
	const singleIDRequest = `{"accessRequestedAccounts":[{"advertiserAccountId":"account-id"}],"streamSubscriptionIds":["sub-id"]}`
	tests := map[string]struct {
		status   int
		request  string
		response string
	}{
		"/adsApi/v1/create/streamSubscriptions": {
			status: http.StatusMultiStatus,
			request: `{
				"accessRequestedAccounts":[{"advertiserAccountId":"account-id"}],
				"streamSubscriptions":[{
					"configuration":{"dataset":{"datasetId":"ads-performance-v1"}},
					"destination":{"s3Destination":{"bucketArn":"arn:aws:s3:::data","notification":{"queueArn":"arn:aws:sqs:example"}}}
				}]
			}`,
			response: `{"success":[{"index":0,"streamSubscription":` + subscription + `}],"errors":[]}`,
		},
		"/adsApi/v1/retrieve/streamSubscriptions": {
			status:   http.StatusMultiStatus,
			request:  singleIDRequest,
			response: `{"errors":[{"index":0,"errors":[{"code":"CONFLICT","message":"retry"}]}]}`,
		},
		"/adsApi/v1/delete/streamSubscriptions": {
			status:   http.StatusMultiStatus,
			request:  singleIDRequest,
			response: `{"error":[{"index":0,"errors":[{"code":"FORBIDDEN","message":"not authorized"}]}]}`,
		},
		"/adsApi/v1/query/streamSubscriptions": {
			status:   http.StatusOK,
			request:  `{"accessRequestedAccounts":[{"advertiserAccountId":"account-id"}],"maxResults":25,"nextToken":"page-2"}`,
			response: `{"nextToken":"page-3","streamSubscriptions":[` + subscription + `]}`,
		},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expected, ok := tests[r.URL.Path]
		if r.Method != http.MethodPost || !ok {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var gotJSON, wantJSON any
		if err := json.NewDecoder(r.Body).Decode(&gotJSON); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if err := json.Unmarshal([]byte(expected.request), &wantJSON); err != nil || !reflect.DeepEqual(gotJSON, wantJSON) {
			t.Errorf("unexpected request at %s: got %v, want %v, error %v", r.URL.Path, gotJSON, wantJSON, err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(expected.status)
		_, _ = io.WriteString(w, expected.response)
	}))
	t.Cleanup(server.Close)

	cfg := &pkg.Configuration{Servers: pkg.ServerConfigurations{{URL: server.URL}}, HTTPClient: server.Client()}
	service := NewAPIClient(cfg).StreamSubscriptionsAPI
	ctx := context.Background()
	accounts := []AccessRequestedAccount{{AdvertiserAccountId: "account-id"}}
	created, _, err := service.CreateStreamSubscription(ctx).CreateStreamSubscriptionRequest(CreateStreamSubscriptionRequest{
		AccessRequestedAccounts: accounts,
		StreamSubscriptions: []StreamSubscriptionCreate{{
			Configuration: CreateStreamSubscriptionConfiguration{
				Dataset: CreateStreamSubscriptionDatasetConfiguration{DatasetId: "ads-performance-v1"},
			},
			Destination: CreateStreamSubscriptionDestination{S3Destination: CreateS3Destination{
				BucketArn: "arn:aws:s3:::data", Notification: CreateSqsDestination{QueueArn: "arn:aws:sqs:example"},
			}},
		}},
	}).Execute()
	if err != nil || len(created.Success) != 1 || created.Success[0].StreamSubscription.Status != SubscriptionStatusActive {
		t.Fatalf("create result: %v %v", created, err)
	}

	ids := []string{created.Success[0].StreamSubscription.StreamSubscriptionId}
	retrieved, response, err := service.RetrieveStreamSubscription(ctx).RetrieveStreamSubscriptionRequest(RetrieveStreamSubscriptionRequest{
		AccessRequestedAccounts: accounts, StreamSubscriptionIds: ids,
	}).Execute()
	if err != nil || response.StatusCode != http.StatusMultiStatus || len(retrieved.Error) != 1 ||
		len(retrieved.Error[0].Errors) != 1 || retrieved.Error[0].Errors[0].Code != ErrorCodeConflict {
		t.Fatalf("retrieve multi-status result: %v %v %v", retrieved, response, err)
	}
	deleted, _, err := service.DeleteStreamSubscription(ctx).DeleteStreamSubscriptionRequest(DeleteStreamSubscriptionRequest{
		AccessRequestedAccounts: accounts, StreamSubscriptionIds: ids,
	}).Execute()
	if err != nil || len(deleted.Error) != 1 || len(deleted.Error[0].Errors) != 1 || deleted.Error[0].Errors[0].Code != ErrorCodeForbidden {
		t.Fatalf("delete multi-status result: %v %v", deleted, err)
	}

	queried, _, err := service.QueryStreamSubscription(ctx).QueryStreamSubscriptionRequest(QueryStreamSubscriptionRequest{
		AccessRequestedAccounts: accounts,
		MaxResults:              pkg.Ptr(int32(25)),
		NextToken:               "page-2",
	}).Execute()
	if err != nil || queried.NextToken != "page-3" || len(queried.StreamSubscriptions) != 1 ||
		queried.StreamSubscriptions[0].Destination.S3Destination.Notification.QueueArn != "arn:aws:sqs:example" {
		t.Fatalf("query result: %v %v", queried, err)
	}
}
