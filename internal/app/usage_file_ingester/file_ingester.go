package usage_file_ingester

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"paliq-usage/configs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"paliq-usage/internal/pkg/kinesis_lib"
	"paliq-usage/internal/pkg/paliq_errors"
	"paliq-usage/internal/pkg/s3_lib"
	"paliq-usage/internal/pkg/utils"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambdacontext"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
)

const prospectiveHeaderBytes = 10000

var (
	regCompile = regexp.MustCompile(`[^a-zA-Z0-9 ]+`)
)

type FileIngester struct {
	kinesisClient         *kinesis_lib.Client
	s3Client              *s3_lib.S3Client
	db                    *dal.Queries
	pgxConn               *pgx.Conn
	ingestionBucket       string
	jcClient              *job_control.JobControlClient
	timeOver              *time.Timer
	maxChunkBytes         int
	maxChunkWorkersSize   int
	maxJobTimeOverSeconds int
	maxMetricsInRequest   int
	fileTypeExt           string
	//metricGroupToAttributeTypeMap map[string]map[string]string
	csvColumnIndex                map[string]int
	fileBytesStartPosition        int
	fileMetricRecordsCount        int
	metricGroupToFileMinTimestamp map[string]time.Time
	metricGroupToFileMaxTimestamp map[string]time.Time
}

type chunk struct {
	position                      int
	startByte                     int
	endByte                       int
	done                          bool
	metricRecordsCount            int
	prefixBytes                   []byte
	suffixBytes                   []byte
	key                           string
	metricGroupToFileMinTimestamp map[string]time.Time
	metricGroupToFileMaxTimestamp map[string]time.Time
}

func NewFileIngester(c *configs.Config, opts ...func(s *FileIngester)) (*FileIngester, error) {
	cfg := configs.GetConfig()
	ctx := context.Background()
	log.Info("NewFileIngester, and cfg is ", cfg)
	fI := &FileIngester{}
	for _, opt := range opts {
		opt(fI)
	}
	fI.maxChunkBytes = cfg.MaxChunkBytes
	fI.maxChunkWorkersSize = cfg.MaxChunkWorkersSize
	fI.maxJobTimeOverSeconds = cfg.MaxJobTimeOverSeconds
	fI.maxMetricsInRequest = cfg.MaxMetricsInRequest
	jcClient, err := job_control.NewJobControlClient(c.JobControlTable, c.Region)
	if err != nil {
		log.Error("Could not initialize the TypedJob Control client..", err)
		return nil, err
	}
	fI.jcClient = jcClient
	ingestionBucket := cfg.MetricsIngestionBucket
	if ingestionBucket == "" {
		log.Error("Ingestion bucket not defined")
		return nil, errors.New("ingestion bucket not defined")
	}
	fI.ingestionBucket = ingestionBucket
	s3Client, err := s3_lib.NewS3Client(c.Region)
	if err != nil {
		log.Error("Could not initialize the S3 client..", err)
		return nil, err
	}
	fI.s3Client = s3Client
	kinesisClient, err := kinesis_lib.NewClient(ctx, c.MetricsKinesisStream)
	if err != nil {
		log.Error("Could not initialize the Kinesis client..", err)
		return nil, err
	}
	fI.kinesisClient = kinesisClient
	timeOver := time.NewTimer(1 * time.Microsecond)
	fI.timeOver = timeOver
	dbPassword, err := utils.GetParameterWithDecryption(cfg.DbPasswordStore)
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, dbPassword, strings.Split(cfg.DbUrl, ":")[0], cfg.DbPort, cfg.DbName)

	pgxConn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		log.Error("Could not initialize File ingester: : Failed connecting to Postgres App DB", err)
		return nil, err
	}
	fI.pgxConn = pgxConn
	queries := dal.New(pgxConn)
	fI.db = queries
	log.Infof("Done NewFileIngester")
	return fI, nil
}

func (f *FileIngester) ConsumeSQSEvent(ctx context.Context, events *events.SQSEvent) error {
	lC, _ := lambdacontext.FromContext(ctx)
	log.Infof("ConsumeSQSEvent: %s  ", lC.AwsRequestID)

	if len(events.Records) > 1 {
		log.Error("Invalid number of SQS records configured. Please reconfigure batch size")
		return errors.New("bad sqs batch size configuration. Should be set to 1")
	}
	rec := events.Records[0]
	snsWrapper := entities.SNSWrapper{}
	err := json.Unmarshal([]byte(rec.Body), &snsWrapper)
	if err != nil {
		log.Error("unable to parse association data from the sqs, error occurred", err)
		return err
	}
	eventMessageRecords := entities.EventMessageRecords{}
	err = json.Unmarshal([]byte(snsWrapper.Message), &eventMessageRecords)
	if err != nil {
		log.Error("unable to parse association data from the sqs, error occurred", err)
		return err
	}
	if len(eventMessageRecords.Records) > 1 {
		log.Error("Invalid number of S3 to SNS records configured. Please reconfigure S3 Events")
	}
	record := eventMessageRecords.Records[0]
	key := record.S3.S3Object.Key
	log.Infof("processing file %s", key)
	companyIDString, jobID, err := getMetaData(key)
	companyID, err := strconv.ParseInt(companyIDString, 10, 64)
	if err != nil {
		log.Errorf("Recieved a bad file key in message.. %s", key)
		return nil
	}
	f.metricGroupToFileMaxTimestamp = make(map[string]time.Time)
	f.metricGroupToFileMinTimestamp = make(map[string]time.Time)
	f.fileMetricRecordsCount = 0
	//f.metricGroupToAttributeTypeMap, err = f.getMetricGroupToAttributeTypeMap(ctx, companyID)
	if err != nil {
		log.Errorf(" service meters not available for meter group. Not accepting the file: %s    \n%v", key, err)
		return nil
	}
	// Initialize the fileBytesStartPosition to 1.
	f.csvColumnIndex, f.fileBytesStartPosition, err = f.getCSVHeader(f.ingestionBucket, key)
	log.Infof("fileBytesStartPosition: %d ", f.fileBytesStartPosition)
	if err != nil {
		log.Error(err)
		return nil
	}
	compositeKey := job_control.GetMetricsFileIngesterJobKey(companyID, jobID)
	updatedJob, err := f.pickupJob(compositeKey)
	if err != nil {
		log.Errorf("Couldn't pickup job as its already being worked on or done by another worker: job for.. %s", key)
		return nil
	}
	return f.ingestFile(ctx, companyID, f.ingestionBucket, key, jobID, record.S3.S3Object.Size, updatedJob)
}

func (f *FileIngester) getCSVHeader(bucket, key string) (map[string]int, int, error) {
	startFileBytesPosition := 1
	f.fileTypeExt = filepath.Ext(key)
	if f.fileTypeExt != utils.FileTypeExtCsv {
		return nil, startFileBytesPosition, nil
	}
	headerBytes, err := f.s3Client.ReadBytes(bucket, key, 1, prospectiveHeaderBytes)
	if err != nil {
		return nil, startFileBytesPosition, errors.New(fmt.Sprintf(" Error getting the csv header record. Not accepting the file: %s    \n%v", key, err))
	}
	topRecords := splitBytes(headerBytes)
	if len(topRecords) == 0 {
		return nil, startFileBytesPosition, errors.New(" header record not available.")
	} else {
		firstFileRow := 0
		if strings.Contains(topRecords[0], utils.WebkitBoundary) {
			firstFileRow = 4
			for i := 0; i <= 4; i++ {
				startFileBytesPosition = startFileBytesPosition + len([]byte(topRecords[i]))
			}
		}
		columns := strings.Split(topRecords[firstFileRow], ",")
		columnIndices := map[string]int{}
		for index, column := range columns {
			if strings.Contains(strings.ToLower(strings.TrimSpace(column)), FixedColumnTimestamp) {
				column = regCompile.ReplaceAllString(strings.ToLower(strings.TrimSpace(column)), "")
			}
			columnIndices[strings.ToLower(strings.TrimSpace(column))] = index
		}
		return columnIndices, startFileBytesPosition, nil
	}
}

// Reads the file in chunks and inserts into the kinesis stream.
func (f *FileIngester) ingestFile(ctx context.Context, companyID int64, bucket, key, jobID string, fileSize int, job *entities.TypedJob) error {
	chunks := f.chunks(ctx, job, fileSize)
	bufferedChannelSize := len(chunks)
	interrupt := make(chan int)
	jobs := make(chan *chunk, bufferedChannelSize)
	doneToJobUpdater := make(chan *chunk, bufferedChannelSize)
	chunksDoneForward := make(chan *chunk, bufferedChannelSize)
	allDone := make(chan bool)

	log.Infof("Begin ingestFile: companyID:%d, jobID: %s, number of chunks: %d, file size(bytes):%d", companyID, jobID, len(chunks), fileSize)
	for i := 0; i < f.maxChunkWorkersSize; i++ {
		go f.chunkWorker(ctx, companyID, bucket, key, jobID, len(chunks), jobs, doneToJobUpdater, interrupt)
	}
	for _, chunk := range chunks {
		chunk.key = key
		jobs <- chunk
	}

	close(jobs)

	go f.jobUpdater(ctx, companyID, jobID, len(chunks), doneToJobUpdater, chunksDoneForward, job)

	go f.boundariesProcessor(ctx, companyID, chunksDoneForward, len(chunks), allDone, jobID, job)

	// Now just wait for either jobs to be finished, or time limit reached.
	return f.waitReturn(ctx, companyID, allDone, len(chunks), jobID, interrupt, job)
}

func (f *FileIngester) waitReturn(ctx context.Context, companyID int64, allDone chan bool, numberOfChunks int, jobID string, interrupt chan int, job *entities.TypedJob) error {
	deadLine, _ := ctx.Deadline()
	deadLine = deadLine.Add(-10 * time.Second)
	timeoutChannel := time.After(time.Until(deadLine))

	now := time.Now()
	sentAllJobsToChannelTime := now.Unix()

	log.Infof(" Set the request deadLine to %v,  giving it %d seconds.", deadLine, deadLine.Unix()-sentAllJobsToChannelTime)

	select {
	case _ = <-interrupt:
		job.Status = job_control.JobStatusUnprocessable
		f.setJobUnprocessable(job)
		log.Errorf("Unprocessable file. Not returning error as not intending to reprocess this file. companyID: %d , jobID: %s ", companyID, jobID)
		return nil
	case success := <-allDone:
		if success {
			f.sendJobCompletionMarker(ctx, companyID, jobID)
			f.setJobDone(job)
			log.Infof("sentAllJobsToChannelTime:%d and finishedAt: %d, jobChunks: %d", sentAllJobsToChannelTime, time.Now().Unix(), numberOfChunks)
			return nil
		}
		if err := f.setJobRetry(job); err != nil {
			log.Errorf("Could not set job status to retry.. %v", *job)
		}
		log.Errorf("finish job. Couldn't read all chunks. sentAllJobsToChannelTime:%d and finishedAt: %d companyID: %d, jobID: %s", sentAllJobsToChannelTime, time.Now().Unix(), companyID, jobID)
		return errors.New(fmt.Sprintf("couldn't finish ingesting all chunks"))

	case <-timeoutChannel:
		log.Errorf("Couldnt finish on time. sentAllJobsToChannelTime:%d and finishedAt: %d", sentAllJobsToChannelTime, time.Now().Unix())
		if err := f.setJobRetry(job); err != nil {
			log.Errorf("Could not set job status to retry.. %v", *job)
		}
		return errors.New(fmt.Sprintf("couldn't finish ingesting the whole file in time: %d seconds", deadLine.Unix()-sentAllJobsToChannelTime))
	}
}

func (f *FileIngester) sendJobCompletionMarker(ctx context.Context, companyID int64, jobID string) {
	log.Info("sendJobCompletionMarker called..")
	now := time.Now()
	var jobCompletionRecords []*entities.MetricRecord
	dummyCustomerAccountID := jobID
	for meterGroup, fileMinTimestamp := range f.metricGroupToFileMinTimestamp {
		fileMaxTimestamp := f.metricGroupToFileMaxTimestamp[meterGroup]
		timestamps := make(map[string]interface{})
		timestamps[utils.FileMinTimeStamp] = fileMinTimestamp
		timestamps[utils.FileMaxTimeStamp] = fileMaxTimestamp
		jobCompletionRecord := &entities.MetricRecord{Time: now, EventID: &jobID,
			CompanyID: &companyID, ExternalCustomerID: &dummyCustomerAccountID,
			MeterGroup: &meterGroup, Attributes: timestamps,
		}
		jobCompletionRecords = append(jobCompletionRecords, jobCompletionRecord)
	}
	request := entities.PutMetricsRequest{JobID: jobID,
		RequestType: utils.MetricsLoadRequestTypeFileUploadCompletion,
		Metrics:     jobCompletionRecords}
	log.Infof("Send %d metrics, and now sending JobCompletionRecord: %v", f.fileMetricRecordsCount, request)
	f.sendToKinesis(ctx, request)
}

// This go routine reads a chunk of the file from metrics_ingestion_s3 and sends the data to metrics-stream kinesis.
func (f *FileIngester) chunkWorker(ctx context.Context, companyID int64, bucket, key, jobID string, numberOfChunks int, jobs <-chan *chunk, done chan *chunk, interrupt chan int) {
Shell:
	for {
		select {
		case chunkDo := <-jobs:
			if chunkDo == nil {
				break Shell
			}
			if err := f.processChunk(ctx, companyID, bucket, key, jobID, numberOfChunks, chunkDo); err == nil {
				chunkDo.done = true
				f.updateFileMeterGroupTimestamps(chunkDo)
			} else {
				log.Errorf("Error while processing chunk, %v,  %v", *chunkDo, err)
				chunkDo.done = false
				if strings.HasPrefix(err.Error(), paliq_errors.InterruptType) {
					interrupt <- 1
					return
				}
			}
			done <- chunkDo
		}
	}
}

func (f *FileIngester) boundariesProcessor(ctx context.Context, companyID int64, chunksDoneForwarded <-chan *chunk, totalJobChunks int, allDone chan bool, jobID string, job *entities.TypedJob) {
	var chunks []*chunk
	doneCount := 0
	for {
		select {
		case chunkDone, open := <-chunksDoneForwarded:
			if !open && (totalJobChunks == doneCount) {
				log.Infof("Open:%v totalJobChunks:%d  doneCount:%d", open, totalJobChunks, doneCount)
				err := f.processBoundaries(ctx, companyID, chunks, totalJobChunks, jobID, job)
				if err != nil {
					allDone <- false
					log.Errorf("processing boundaries: companyID: %d, jobID: %s, error: %v", companyID, jobID, err)
				}
				allDone <- doneCount == totalJobChunks
			} else if open && chunkDone.done {
				log.Debugf(" chunkDone.done %d,    %v", chunkDone.position, chunkDone.done)
				chunks = append(chunks, chunkDone)
				doneCount++

			}
		}
	}
}

func (f *FileIngester) sendToKinesis(ctx context.Context, putMetricsRequest entities.PutMetricsRequest) error {
	if putMetricsRequest.RequestType == "" {
		putMetricsRequest.RequestType = utils.MetricsLoadRequestTypeFileUpload
	}
	if len(putMetricsRequest.Metrics) > 0 {
		record, _ := json.Marshal(putMetricsRequest)
		err := f.kinesisClient.PutRecord(ctx, string(record), *putMetricsRequest.Metrics[0].EventID)
		if err != nil {
			log.Error("Error inserting to the Kinesis Stream..", err)
			return err
		}
	}
	return nil
}

func getMetaData(key string) (string, string, error) {
	ext := filepath.Ext(key)
	if strings.ToLower(ext) != utils.FileTypeExtCsv && strings.ToLower(ext) != utils.FileTypeExtJson {
		return "", "", errors.New("bad file type extension. Only .csv or .json supported")
	}
	metadata := strings.Split(strings.TrimSuffix(key, ext), utils.S3FileNameDelimiter)
	if len(metadata) <= 2 {
		return "", "", errors.New("bad metrics_ingestion_s3 file key")
	}
	_, err := uuid.Parse(metadata[1])
	return metadata[0], metadata[1], err
}

func (f *FileIngester) getRecordParser(key string) func(recordBytes []byte) (*entities.MetricRecord, error) {
	ext := filepath.Ext(key)
	if strings.ToLower(ext) == utils.FileTypeExtCsv {
		return f.fromCSV
	} else if strings.ToLower(ext) == utils.FileTypeExtJson {
		return f.fromJson
	} else {
		return func(recordBytes []byte) (*entities.MetricRecord, error) {
			return nil, fmt.Errorf("%s: %w", paliq_errors.ErrUnknownFileFormat, errors.New(""))
		}
	}
}

func (f *FileIngester) Shutdown(ctx context.Context) {
	f.pgxConn.Close(ctx)
}
