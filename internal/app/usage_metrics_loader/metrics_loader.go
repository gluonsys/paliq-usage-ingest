package usage_metrics_loader

import (
	"context"
	"encoding/json"
	"github.com/aws/aws-lambda-go/events"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/sqs_lib"
	"paliq-usage/internal/pkg/tsdb"
	"paliq-usage/internal/pkg/utils"
	"time"
)

type CompletedJob struct {
	CompanyID    int64
	JobID        string
	MeterGroup   string
	MinTimestamp time.Time
	MaxTimestamp time.Time
}

type MetricsLoader struct {
	tsdbClient               *tsdb.TsdbClient
	postProcessingSqsClient  *sqs_lib.SqsClient
	aggregatorAdhocSqsClient *sqs_lib.SqsClient
}

func NewMetricsLoader(ctx context.Context, cfg *configs.Config) (*MetricsLoader, error) {
	tsdbOnRds := false
	if cfg.TsdbOnRds == 1 {
		tsdbOnRds = true
		log.Infof(" TSDB on RDS")
	}
	tsdbClient, err := tsdb.NewTsdbClient(ctx, cfg.TsdbHost, cfg.TsdbUser, cfg.TsdbPasswordStore, cfg.TsdbPort, cfg.TsdbDatabase, tsdbOnRds)
	if err != nil {
		log.Error("Could not initialize TSDB Client Loader..", err)
		return nil, err
	}
	log.Infof(" TSDB CLient INitiallized..")

	postProcessingSqsClient, err := sqs_lib.NewSqsClient(cfg.PostProcessingSQSName, cfg.Region)

	if err != nil {
		log.Error("Could not initialize Metrics Loader..", err)
		return nil, err
	}
	aggregatorAdhocSqsClient, err := sqs_lib.NewSqsClient(cfg.AggregationAdhocOutSQSName, cfg.Region)

	if err != nil {
		log.Error("Could not initialize Adhoc Aggregate SQS Client..", err)
		return nil, err
	}

	return &MetricsLoader{tsdbClient: tsdbClient, postProcessingSqsClient: postProcessingSqsClient, aggregatorAdhocSqsClient: aggregatorAdhocSqsClient}, nil
}

// LoadMetrics loads the file(s) into the time series database..
func (ml *MetricsLoader) LoadMetrics(ctx context.Context, event events.KinesisEvent) error {
	var err error
	companyIDToMeterGroupJobs := make(map[int64]map[string]*[]CompletedJob)
	// TODO Zip records before putting in Kinesis, and Unzip them here.
	var allRecords []*entities.MetricRecord
	for _, record := range event.Records {
		var metricsRequest entities.PutMetricsRequest
		log.Infof("metricsRequest: %s", string(record.Kinesis.Data))
		err = json.Unmarshal(record.Kinesis.Data, &metricsRequest)
		if err != nil {
			log.Error("Got ill formatted records.. couldnt parse.. Please add an alert and send this to a DLQ!", string(record.Kinesis.Data))
			continue
		}
		if len(metricsRequest.Metrics) == 0 {
			continue
		}
		allRecords = append(allRecords, metricsRequest.Metrics...)

		// Whenever the request type is Job Completion, it will have only the job completion
		// records of a single company We want to store it to send messages to customers, and to
		// the adhoc aggregator queue.
		if metricsRequest.RequestType == utils.MetricsLoadRequestTypeFileUploadCompletion {
			jobID := metricsRequest.JobID
			for _, requestMetric := range metricsRequest.Metrics {
				companyMeterGroupJobs, found := companyIDToMeterGroupJobs[*requestMetric.CompanyID]
				if !found {
					companyMeterGroupJobs = make(map[string]*[]CompletedJob)
					companyIDToMeterGroupJobs[*metricsRequest.Metrics[0].CompanyID] = companyMeterGroupJobs
				}
				meterGroupJobs, found := companyMeterGroupJobs[*requestMetric.MeterGroup]
				if !found {
					meterGroupJobs = &[]CompletedJob{}
					companyMeterGroupJobs[*requestMetric.MeterGroup] = meterGroupJobs
				}
				minTimestamp, _ := time.Parse(time.RFC3339, requestMetric.Attributes[utils.FileMinTimeStamp].(string))
				maxTimestamp, _ := time.Parse(time.RFC3339, requestMetric.Attributes[utils.FileMaxTimeStamp].(string))
				meterGroupJob := CompletedJob{
					CompanyID:    *requestMetric.CompanyID,
					JobID:        jobID,
					MeterGroup:   *requestMetric.MeterGroup,
					MinTimestamp: minTimestamp,
					MaxTimestamp: maxTimestamp,
				}
				*meterGroupJobs = append(*meterGroupJobs, meterGroupJob)
			}
		}
	}

	if len(allRecords) > 0 {
		//TODO fix Error/Retry etc here. Most likely specific cases require circuit break (instead of a never ending retry loop),
		// or ignoring error and continuing.
		if err = ml.tsdbClient.InsertMetrics(ctx, allRecords); err != nil {
			log.Errorf(" Couldnt insert metrics.. %v", err)
		} else {
			log.Infof(" Inserted metrics successfully.. rows inserted:  %d", len(allRecords))
			ml.sendMessages(ctx, companyIDToMeterGroupJobs)
		}
	}
	log.Infof("Finished inserting to time scale db.. and error is %v", err)
	return err
}

func (ml *MetricsLoader) sendMessages(ctx context.Context, companyIDToMeterGroupJobs map[int64]map[string]*[]CompletedJob) {
	bytes, _ := json.Marshal(companyIDToMeterGroupJobs)
	log.Debugf("companyIDToMeterGroupJobs: \n %s", string(bytes))
	/*sendContextUUID, _ := uuid.NewUUID()
	for _, messageGroup := range postProcessingMessages.MessageGroups {
		deduplicatedMessages := make(map[string]string)
		messageGroupID := sendContextUUID.String() + "-" + strconv.FormatInt(messageGroup.CompanyID, 10) + "-" + messageGroup.ProcessingStatus
		message := entities.MetricPostProcessingEvent{CompanyID: messageGroup.CompanyID, ProcessingStatus: messageGroup.ProcessingStatus}
		for jobID, eventIds := range messageGroup.JobEventIds {
			message.JobID = jobID
			message.Events = eventIds
			deduplicateID := sendContextUUID.String() + strconv.FormatInt(messageGroup.CompanyID, 10) + "-" + jobID
			messageBytes, _ := json.Marshal(message)
			deduplicatedMessages[deduplicateID] = string(messageBytes)
		}
		if err := ml.postProcessingSqsClient.SendMessageBatchWithMessageGroupId(messageGroupID, deduplicatedMessages); err != nil {
			log.Error("Error sending to post processing sqs, ", err)
		}
	}*/
}

func (ml *MetricsLoader) Shutdown(ctx context.Context) {
	ml.tsdbClient.Close(ctx)
}
