// Package exports implements the Amazon Ads campaign metadata export API.
package exports

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/4379711/amz-sdk/advertising/internal/adsapi"
	"github.com/4379711/amz-sdk/pkg"
)

// ExportType identifies the exported entity and its status request media type.
type ExportType string

const (
	Campaigns ExportType = "campaigns"
	AdGroups  ExportType = "adGroups"
	Targets   ExportType = "targets"
	Ads       ExportType = "ads"
)

func (kind ExportType) mediaType() (string, error) {
	switch kind {
	case Campaigns:
		return "application/vnd.campaignsexport.v1+json", nil
	case AdGroups:
		return "application/vnd.adgroupsexport.v1+json", nil
	case Targets:
		return "application/vnd.targetsexport.v1+json", nil
	case Ads:
		return "application/vnd.adsexport.v1+json", nil
	default:
		return "", fmt.Errorf("unknown export type %q", kind)
	}
}

type AdProduct string

const (
	SponsoredBrands   AdProduct = "SPONSORED_BRANDS"
	SponsoredDisplay  AdProduct = "SPONSORED_DISPLAY"
	SponsoredProducts AdProduct = "SPONSORED_PRODUCTS"
)

type EntityState string

const (
	Archived EntityState = "ARCHIVED"
	Enabled  EntityState = "ENABLED"
	Paused   EntityState = "PAUSED"
)

// ExportFilter restricts an export by ad product and entity state.
type ExportFilter struct {
	AdProductFilter []AdProduct   `json:"adProductFilter,omitempty"`
	StateFilter     []EntityState `json:"stateFilter,omitempty"`
}

type TargetLevel string

const (
	AdGroupLevel  TargetLevel = "AD_GROUP"
	CampaignLevel TargetLevel = "CAMPAIGN"
)

type TargetType string

const (
	Audience                TargetType = "AUDIENCE"
	Auto                    TargetType = "AUTO"
	ContentCategory         TargetType = "CONTENT_CATEGORY"
	Keyword                 TargetType = "KEYWORD"
	Product                 TargetType = "PRODUCT"
	ProductAudience         TargetType = "PRODUCT_AUDIENCE"
	ProductCategory         TargetType = "PRODUCT_CATEGORY"
	ProductCategoryAudience TargetType = "PRODUCT_CATEGORY_AUDIENCE"
	Theme                   TargetType = "THEME"
)

type TargetExportFilter struct {
	ExportFilter
	NegativeFilter    []bool        `json:"negativeFilter,omitempty"`
	TargetLevelFilter []TargetLevel `json:"targetLevelFilter,omitempty"`
	TargetTypeFilter  []TargetType  `json:"targetTypeFilter,omitempty"`
}

type ExportStatus string

const (
	ExportProcessing ExportStatus = "PROCESSING"
	ExportInProgress ExportStatus = "IN_PROGRESS"
	ExportCompleted  ExportStatus = "COMPLETED"
	ExportFailed     ExportStatus = "FAILED"
)

type ExportError struct {
	ErrorCode *string `json:"errorCode,omitempty"`
	Message   string  `json:"message"`
}

// Export represents the status of a request and the signed download URL once ready.
type Export struct {
	ExportID     string       `json:"exportId"`
	Status       ExportStatus `json:"status"`
	CreatedAt    *time.Time   `json:"createdAt,omitempty"`
	Error        *ExportError `json:"error,omitempty"`
	FileSize     *float64     `json:"fileSize,omitempty"`
	GeneratedAt  *time.Time   `json:"generatedAt,omitempty"`
	URL          *string      `json:"url,omitempty"`
	URLExpiresAt *time.Time   `json:"urlExpiresAt,omitempty"`
}

type APIClient struct {
	ExportsAPI *ExportsAPIService
}

type GenericOpenAPIError = adsapi.GenericOpenAPIError
type ErrorResponse = adsapi.ErrorResponse

type ExportsAPIService struct {
	cfg *pkg.Configuration
}

func NewAPIClient(cfg *pkg.Configuration) *APIClient {
	return &APIClient{ExportsAPI: &ExportsAPIService{cfg: cfg}}
}

func (c *APIClient) GetConfig() *pkg.Configuration {
	return c.ExportsAPI.cfg
}

type ExportRequest[Filter any] struct {
	ctx       context.Context
	cfg       *pkg.Configuration
	operation string
	kind      ExportType
	filter    Filter
}

func (r ExportRequest[Filter]) Body(filter Filter) ExportRequest[Filter] {
	r.filter = filter
	return r
}

func (r ExportRequest[Filter]) Execute() (*Export, *http.Response, error) {
	medium, err := r.kind.mediaType()
	if err != nil {
		return nil, nil, err
	}
	return adsapi.Do[Export](r.ctx, r.cfg, r.operation, http.MethodPost, "/"+string(r.kind)+"/export", medium, medium, r.filter)
}

func (a *ExportsAPIService) CampaignExport(ctx context.Context) ExportRequest[ExportFilter] {
	return ExportRequest[ExportFilter]{ctx: ctx, cfg: a.cfg, operation: "ExportsAPIService.CampaignExport", kind: Campaigns}
}

func (a *ExportsAPIService) AdGroupExport(ctx context.Context) ExportRequest[ExportFilter] {
	return ExportRequest[ExportFilter]{ctx: ctx, cfg: a.cfg, operation: "ExportsAPIService.AdGroupExport", kind: AdGroups}
}

func (a *ExportsAPIService) TargetExport(ctx context.Context) ExportRequest[TargetExportFilter] {
	return ExportRequest[TargetExportFilter]{ctx: ctx, cfg: a.cfg, operation: "ExportsAPIService.TargetExport", kind: Targets}
}

func (a *ExportsAPIService) AdExport(ctx context.Context) ExportRequest[ExportFilter] {
	return ExportRequest[ExportFilter]{ctx: ctx, cfg: a.cfg, operation: "ExportsAPIService.AdExport", kind: Ads}
}

type GetExportRequest struct {
	ctx      context.Context
	cfg      *pkg.Configuration
	exportID string
	kind     ExportType
}

func (a *ExportsAPIService) GetExport(ctx context.Context, exportID string, kind ExportType) GetExportRequest {
	return GetExportRequest{ctx: ctx, cfg: a.cfg, exportID: exportID, kind: kind}
}

func (r GetExportRequest) Execute() (*Export, *http.Response, error) {
	if r.exportID == "" {
		return nil, nil, fmt.Errorf("export ID is required")
	}
	medium, err := r.kind.mediaType()
	if err != nil {
		return nil, nil, err
	}
	path := "/exports/" + url.PathEscape(r.exportID)
	return adsapi.Do[Export](r.ctx, r.cfg, "ExportsAPIService.GetExport", http.MethodGet, path, medium, medium, nil)
}
