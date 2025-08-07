package utils

const (
	MetricsLoadRequestTypeRest                 = "REST_TYPE"
	MetricsLoadRequestTypeFileUpload           = "FILE_UPLOAD_TYPE"
	MetricsLoadRequestTypeFileUploadCompletion = "FILE_UPLOAD_TYPE_COMPLETE"
	PostProcessingMessageMetadataSeparator     = "|"
	ProcessingStatusSuccess                    = "SUCCESS"
	ProcessingStatusFailure                    = "FAILURE"
	UserIdContextKey                           = "user_id"
	CompanyIdContextKey                        = "company_id"
	S3PreSignedURLExpiresInMinutes             = 180
	S3FileNameDelimiter                        = "_"
	FileTypeExtJson                            = ".json"
	FileTypeExtCsv                             = ".csv"
	BillingScheduleWithCustomerPlan            = "billingScheduleWithCustomerPlan"
	BillingScheduleWithServicePricing          = "billingScheduleWithServicePricing"

	PricingTypeUsage  = "usage"
	PricingTypeFixed  = "fixed"
	PricingTypeVolume = "volume"
	PricingTypeTiered = "tiered"
	// PricingTypeTieredAlt TODO Fix data later to change tier to tiered in pricing plan and then remove this.
	PricingTypeTieredAlt = "tier"

	WebkitBoundary = "WebKitFormBoundary"

	FileMinTimeStamp       = "FileMinTimeStamp"
	FileMaxTimeStamp       = "FileMaxTimeStamp"
	FileMetricRecordsCount = "FileMetricRecordsCount"

	SyncTypeTo          = "SYNC_TO"
	SyncTypeFrom        = "SYNC_FROM"
	SyncEntityAccountId = "ACCOUNT_ID"
	SyncEntityAccount   = "ACCOUNT"
	SyncEntityPayment   = "PAYMENT"
	SyncEntityProduct   = "PRODUCT"
	SyncEntityCharges   = "CHARGES"
)
