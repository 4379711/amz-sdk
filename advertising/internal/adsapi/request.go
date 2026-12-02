package adsapi

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/4379711/amz-sdk/pkg"
	"github.com/bytedance/sonic"
)

// GenericOpenAPIError preserves the HTTP failure payload and its decoded model when available.
type GenericOpenAPIError struct {
	status string
	body   []byte
	model  *ErrorResponse
}

func (e *GenericOpenAPIError) Error() string { return e.status }
func (e *GenericOpenAPIError) Body() []byte  { return e.body }
func (e *GenericOpenAPIError) Model() any {
	if e.model == nil {
		return nil
	}
	return e.model
}

// ErrorResponse is the body returned for a request-level HTTP failure.
type ErrorResponse struct {
	Code string `json:"code"`
	// Exports names its request error code differently from Unified Ads APIs.
	ErrorCode string `json:"errorCode,omitempty"`
	Message   string `json:"message"`
}

// Post sends a JSON request with a required body.
func Post[Response, Body any](ctx context.Context, cfg *pkg.Configuration, operation, path string, body *Body) (*Response, *http.Response, error) {
	if body == nil {
		return nil, nil, fmt.Errorf("%s: request body is required", operation)
	}
	return Do[Response](ctx, cfg, operation, http.MethodPost, path, "application/json", "application/json", body)
}

// Do sends an Ads API request through Configuration's HTTP client so that
// regional endpoints, authentication, and token renewal remain caller-controlled.
func Do[Response any](ctx context.Context, cfg *pkg.Configuration, operation, method, path, contentType, accept string, body any) (*Response, *http.Response, error) {
	base, err := cfg.ServerURLWithContext(ctx, operation)
	if err != nil {
		return nil, nil, err
	}
	endpoint, err := url.Parse(strings.TrimRight(base, "/") + path)
	if err != nil {
		return nil, nil, err
	}
	if cfg.Host != "" {
		endpoint.Host = cfg.Host
	}
	if cfg.Scheme != "" {
		endpoint.Scheme = cfg.Scheme
	}

	var requestBody []byte
	if body != nil {
		requestBody, err = sonic.Marshal(body)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: encode request: %w", operation, err)
		}
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint.String(), bytes.NewReader(requestBody))
	if err != nil {
		return nil, nil, err
	}
	for key, value := range cfg.DefaultHeader {
		request.Header.Set(key, value)
	}
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	if accept != "" {
		request.Header.Set("Accept", accept)
	}
	if cfg.UserAgent != "" && request.Header.Get("User-Agent") == "" {
		request.Header.Set("User-Agent", cfg.UserAgent)
	}

	client := cfg.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	if cfg.Debug {
		pkg.DefaultLogger.Debug("ads api request", "operation", operation, "method", method, "path", endpoint.Path)
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, response, err
	}
	if cfg.Debug {
		pkg.DefaultLogger.Debug("ads api response", "operation", operation, "status", response.StatusCode)
	}
	payload, err := io.ReadAll(response.Body)
	_ = response.Body.Close()
	response.Body = io.NopCloser(bytes.NewReader(payload))
	if err != nil {
		return nil, response, err
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		apiErr := &GenericOpenAPIError{status: response.Status, body: payload}
		var model ErrorResponse
		if sonic.Unmarshal(payload, &model) == nil && (model.Code != "" || model.ErrorCode != "" || model.Message != "") {
			apiErr.model = &model
		}
		return nil, response, apiErr
	}
	if len(payload) == 0 {
		return nil, response, nil
	}
	var result Response
	if err := sonic.Unmarshal(payload, &result); err != nil {
		return nil, response, fmt.Errorf("%s: decode response: %w", operation, err)
	}
	return &result, response, nil
}
