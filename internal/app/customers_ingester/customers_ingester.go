package customers_ingester

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambdacontext"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"paliq-usage/internal/pkg/s3_lib"
	"paliq-usage/internal/pkg/utils"
	"path/filepath"
	"strconv"
	"strings"
)

type FileIngester struct {
	s3Client        *s3_lib.S3Client
	db              *dal.Queries
	pgxConn         *pgx.Conn
	ingestionBucket string
	jcClient        *job_control.JobControlClient
}

func NewFileIngester(c *configs.Config, opts ...func(s *FileIngester)) (*FileIngester, error) {
	cfg := configs.GetConfig()
	ctx := context.Background()
	log.Info("NewFileIngester, and cfg is ", cfg)
	fI := &FileIngester{}
	for _, opt := range opts {
		opt(fI)
	}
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
	log.Infof(" Starting customers ingestion for companyID:%d, jobID:%s", companyID, jobID)
	return nil
}

func getMetaData(key string) (string, string, error) {
	ext := filepath.Ext(key)
	if strings.ToLower(ext) != utils.FileTypeExtCsv && strings.ToLower(ext) != utils.FileTypeExtJson {
		return "", "", errors.New("bad file type extension. Only .csv or .json supported")
	}
	metadata := strings.Split(strings.TrimSuffix(key, ext), utils.S3FileNameDelimiter)
	if len(metadata) != 2 {
		return "", "", errors.New("bad customer_ingestion_s3 file key")
	}
	return metadata[0], metadata[1], nil
}

func (f *FileIngester) Shutdown(ctx context.Context) {
	f.pgxConn.Close(ctx)
}
