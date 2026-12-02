package spapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/4379711/amz-sdk/pkg"
)

type Request struct {
	Operation   string
	Method      string
	Path        string
	Query       url.Values
	Headers     map[string]string
	Body        any
	SandboxOnly bool
}

func Execute(ctx context.Context, cfg *pkg.Configuration, request Request, result, errorModel any) (*http.Response, error) {
	base, err := cfg.ServerURLWithContext(ctx, request.Operation)
	if err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(strings.TrimRight(base, "/") + request.Path)
	if err != nil {
		return nil, err
	}
	if cfg.Host != "" {
		endpoint.Host = cfg.Host
	}
	if cfg.Scheme != "" {
		endpoint.Scheme = cfg.Scheme
	}
	if request.SandboxOnly && IsProductionEndpoint(endpoint.Hostname()) {
		return nil, fmt.Errorf("%s requires a Selling Partner API sandbox endpoint", request.Operation)
	}
	endpoint.RawQuery = request.Query.Encode()

	var body io.Reader
	if request.Body != nil {
		data, err := json.Marshal(request.Body)
		if err != nil {
			return nil, fmt.Errorf("%s: encode request: %w", request.Operation, err)
		}
		body = bytes.NewReader(data)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, request.Method, endpoint.String(), body)
	if err != nil {
		return nil, err
	}
	for key, value := range cfg.DefaultHeader {
		req.Header.Set(key, value)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for key, value := range request.Headers {
		req.Header.Set(key, value)
	}
	if req.Header.Get("X-Amz-Date") == "" {
		req.Header.Set("X-Amz-Date", time.Now().UTC().Format("20060102T150405Z"))
	}
	if req.UserAgent() == "" {
		userAgent := cfg.UserAgent
		if userAgent == "" || userAgent == "goland/NB" {
			userAgent = "amz-sdk/dev (Language=Go)"
		}
		req.Header.Set("User-Agent", userAgent)
	}

	client := cfg.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return resp, err
	}
	data, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewReader(data))
	if err != nil {
		return resp, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		var model any
		if errorModel != nil && json.Unmarshal(data, errorModel) == nil {
			model = errorModel
		}
		return resp, &ResponseError{status: resp.Status, body: data, model: model}
	}
	if result != nil && (len(data) != 0 || resp.StatusCode != http.StatusNoContent) {
		if err := json.Unmarshal(data, result); err != nil {
			return resp, fmt.Errorf("%s: decode response: %w", request.Operation, err)
		}
	}
	return resp, nil
}

// IsProductionEndpoint identifies Amazon's public production SP-API hosts.
func IsProductionEndpoint(host string) bool {
	switch strings.ToLower(strings.TrimSuffix(host, ".")) {
	case "sellingpartnerapi-na.amazon.com", "sellingpartnerapi-eu.amazon.com", "sellingpartnerapi-fe.amazon.com":
		return true
	default:
		return false
	}
}

// ResponseError is a non-success HTTP response from the Selling Partner API.
type ResponseError struct {
	status string
	body   []byte
	model  any
}

func (e *ResponseError) Error() string { return e.status }
func (e *ResponseError) Body() []byte  { return e.body }
func (e *ResponseError) Model() any    { return e.model }
