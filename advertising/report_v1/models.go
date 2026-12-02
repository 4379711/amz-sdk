// Package report_v1 implements the Amazon Ads Unified Reporting API.
// API contract: https://advertising.amazon.com/API/docs/en-us/api-spec-v1-reports
package report_v1

import "time"

type ReportFormat string

const (
	ReportFormatCSV                 ReportFormat = "CSV"
	ReportFormatGzipJSON            ReportFormat = "GZIP_JSON"
	ReportFormatPartitionedCSV      ReportFormat = "PARTITIONED_CSV"
	ReportFormatPartitionedGzipJSON ReportFormat = "PARTITIONED_GZIP_JSON"
)

type ReportStatus string

const (
	ReportStatusPending    ReportStatus = "PENDING"
	ReportStatusProcessing ReportStatus = "PROCESSING"
	ReportStatusCompleted  ReportStatus = "COMPLETED"
	ReportStatusFailed     ReportStatus = "FAILED"
)

type ReportWarningCode string

const (
	ReportWarningCodeDateLimited        ReportWarningCode = "DATE_LIMITED"
	ReportWarningCodeNoPermission       ReportWarningCode = "NO_PERMISSION"
	ReportWarningCodePendingDeprecation ReportWarningCode = "PENDING_DEPRECATION"
)

type ManagerAccountDspGrouping string

const (
	ManagerAccountDspGroupingDspAdvertiserAccount    ManagerAccountDspGrouping = "DSP_ADVERTISER_ACCOUNT"
	ManagerAccountDspGroupingGlobalAdvertiserAccount ManagerAccountDspGrouping = "GLOBAL_ADVERTISER_ACCOUNT"
)

// CurrencyCode is the three-letter currency code supported by the reporting API.
type CurrencyCode string

type ComparisonOperator string

const (
	ComparisonOperatorEquals ComparisonOperator = "EQUALS"
	ComparisonOperatorIn     ComparisonOperator = "IN"
)

type ErrorCode string

const (
	ErrorCodeBadRequest      ErrorCode = "BAD_REQUEST"
	ErrorCodeContentTooLarge ErrorCode = "CONTENT_TOO_LARGE"
	ErrorCodeForbidden       ErrorCode = "FORBIDDEN"
	ErrorCodeInternalError   ErrorCode = "INTERNAL_ERROR"
	ErrorCodeNotFound        ErrorCode = "NOT_FOUND"
	ErrorCodeTooManyRequests ErrorCode = "TOO_MANY_REQUESTS"
	ErrorCodeUnauthorized    ErrorCode = "UNAUTHORIZED"
)

// ReportCreateAccessRequestedAccountItem identifies an advertiser or manager account.
// Set one of AdvertiserAccountId and ManagerAccountId.
type ReportCreateAccessRequestedAccountItem struct {
	AdvertiserAccountId string `json:"advertiserAccountId,omitempty"`
	ManagerAccountId    string `json:"managerAccountId,omitempty"`
}

type CreateReportRequest struct {
	AccessRequestedAccounts []ReportCreateAccessRequestedAccountItem `json:"accessRequestedAccounts"`
	Reports                 []ReportCreate                           `json:"reports"`
}

type RetrieveReportRequest struct {
	ReportIds []string `json:"reportIds"`
}

type DeleteReportRequest struct {
	ReportIds []string `json:"reportIds"`
}

type ReportCreate struct {
	CurrencyOfView            CurrencyCode              `json:"currencyOfView,omitempty"`
	Format                    ReportFormat              `json:"format"`
	ManagerAccountDspGrouping ManagerAccountDspGrouping `json:"managerAccountDspGrouping,omitempty"`
	Periods                   []CreateReportPeriod      `json:"periods"`
	Query                     CreateReportingQuery      `json:"query"`
}

type Report struct {
	CompletedDateTime         *time.Time                `json:"completedDateTime,omitempty"`
	CompletedReportParts      []ReportPart              `json:"completedReportParts,omitempty"`
	CreationDateTime          time.Time                 `json:"creationDateTime"`
	CurrencyOfView            CurrencyCode              `json:"currencyOfView,omitempty"`
	FailureCode               string                    `json:"failureCode,omitempty"`
	FailureReason             string                    `json:"failureReason,omitempty"`
	Format                    ReportFormat              `json:"format"`
	LastUpdatedDateTime       time.Time                 `json:"lastUpdatedDateTime"`
	ManagerAccountDspGrouping ManagerAccountDspGrouping `json:"managerAccountDspGrouping,omitempty"`
	Periods                   []ReportPeriod            `json:"periods"`
	Query                     ReportingQuery            `json:"query"`
	ReportId                  string                    `json:"reportId"`
	Status                    ReportStatus              `json:"status"`
	Warnings                  []ReportWarning           `json:"warnings,omitempty"`
}

type ReportPeriod struct {
	DatePeriod DatePeriod `json:"datePeriod"`
}

// DatePeriod describes inclusive dates in YYYY-MM-DD format.
type DatePeriod struct {
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

type CreateReportPeriod = ReportPeriod
type CreateDatePeriod = DatePeriod

type ReportingQuery struct {
	Fields []string `json:"fields"`
	Filter *Filter  `json:"filter,omitempty"`
}

// Filter is a recursive expression. Set And for a composite predicate or On for a comparison.
type Filter struct {
	And *CompositePredicate  `json:"and,omitempty"`
	On  *ComparisonPredicate `json:"on,omitempty"`
}

type CompositePredicate struct {
	Filters []Filter `json:"filters"`
}

type ComparisonPredicate struct {
	ComparisonOperator ComparisonOperator `json:"comparisonOperator"`
	Field              string             `json:"field"`
	Not                bool               `json:"not"`
	Values             []string           `json:"values"`
}

type CreateReportingQuery = ReportingQuery
type CreateFilter = Filter
type CreateCompositePredicate = CompositePredicate
type CreateComparisonPredicate = ComparisonPredicate

type ReportPart struct {
	SizeInBytes           int64     `json:"sizeInBytes"`
	URL                   string    `json:"url"`
	URLExpirationDateTime time.Time `json:"urlExpirationDateTime"`
}

type ReportWarning struct {
	Field        string              `json:"field"`
	WarningCodes []ReportWarningCode `json:"warningCodes"`
}

// ReportMultiStatusResponse holds per-item results for the HTTP 207 response.
type ReportMultiStatusResponse struct {
	Error   []ErrorsIndex              `json:"error,omitempty"`
	Success []ReportMultiStatusSuccess `json:"success,omitempty"`
}

type ReportMultiStatusSuccess struct {
	Index  int32  `json:"index"`
	Report Report `json:"report"`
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
