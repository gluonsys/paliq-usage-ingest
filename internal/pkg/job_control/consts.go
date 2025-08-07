package job_control

const (
	JobStatusRetry                 = "RETRY"
	JobStatusActive                = "ACTIVE"
	JobStatusDone                  = "DONE"
	JobStatusUnprocessable         = "UNPROCESSABLE"
	JobStatusWaitingFileUpload     = "AWAITING_UPLOAD"
	DynamoFieldJobType             = "Type"
	DynamoFieldCreatedAt           = "CA"
	DynamoFieldCID                 = "CID"
	DynamoFieldJobID               = "TypedJobID"
	DynamoFieldUpdatedAt           = "UA"
	DynamoFieldStatus              = "Status"
	DynamoFieldExpiresAt           = "EA"
	DynamoFieldStatusDetail        = "SD"
	DynamoFieldOwner               = "OWNR"
	DynamoFieldBeginAt             = "BEGIN_AT"
	DynamoFieldEndAT               = "END_AT"
	JobInitialExpiresInMinutes     = 30  // ~ 6 months.
	JobFinalExpiresInDays          = 240 // ~ 8 months
	LocationS3Ingest               = "S3"
	LocationS3IngestChunksCount    = "CCOUNT"
	LocationS3IngestChunkSize      = "S3CHUNKSIZE"
	LocationS3IngestChunksDone     = "CDONE"
	LocationS3IngestBoundariesDone = "BDONE"
	LocationTimeSeries             = "TS"
	LocationPostgres               = "PG"
)
