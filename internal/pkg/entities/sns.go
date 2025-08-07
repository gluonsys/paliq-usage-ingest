package entities

// SNSWrapper is a wrapper struct for the contents of a message that got sent from sns to sqs.
type SNSWrapper struct {
	Message string `json:"Message"`
}

type EventMessageRecords struct {
	Records []EventRecord `json:"Records"`
}

type EventRecord struct {
	S3 S3 `json:"s3"`
}

type S3 struct {
	S3Object S3Object `json:"object"`
}

type S3Object struct {
	Key  string `json:"key"`
	Size int    `json:"size"`
}
