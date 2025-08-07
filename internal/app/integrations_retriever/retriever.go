package integrations_retriever

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/aws/aws-lambda-go/events"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"paliq-usage/internal/pkg/s3_lib"
	"paliq-usage/internal/pkg/sqs_lib"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

// TODO this can be made a file export and copy later. Export from TimeScale to a file and
// import the file into postgres customer usages table.

const (
	integrations = "integrations"
)

type Retriever struct {
	db                                     *dal.Queries
	pgxConn                                *pgx.Conn
	jcClient                               *job_control.JobControlClient
	s3Client                               *s3_lib.S3Client
	integrationsAutoMergeAccountsSqsClient *sqs_lib.SqsClient
	integrationsAutoMergeAccountsSQS       string
	appRegion                              string
	appEnv                                 string
}

func NewRetriever(ctx context.Context, cfg *configs.Config, opts ...func(s *Retriever)) (*Retriever, error) {
	a := &Retriever{}
	jcClient, err := job_control.NewJobControlClient(cfg.JobControlTable, cfg.Region)
	if err != nil {
		log.Error("Could not initialize the TypedJob Control client..", err)
		return nil, err
	}
	a.jcClient = jcClient
	dbPassword, err := utils.GetParameterWithDecryption(cfg.DbPasswordStore)
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, dbPassword, strings.Split(cfg.DbUrl, ":")[0], cfg.DbPort, cfg.DbName)
	pgxConn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		log.Error("Could not initialize Retriever: : Failed connecting to Postgres App DB", err)
		return nil, err
	}
	a.pgxConn = pgxConn
	queries := dal.New(pgxConn)
	a.db = queries
	a.appEnv = cfg.Environment
	a.appRegion = cfg.Region
	a.integrationsAutoMergeAccountsSQS = cfg.IntegrationsAutoMergeAccountsSQSName
	s3Client, err := s3_lib.NewS3Client(cfg.Region)
	if err != nil {
		log.Error("Could not initialize the S3 client..", err)
		return nil, err
	}
	a.s3Client = s3Client
	integrationsAutoMergeAccountsSqsClient, err := sqs_lib.NewSqsClient(cfg.IntegrationsAutoMergeAccountsSQSName, cfg.Region)
	if err != nil {
		log.Error("Could not initialize retriever's sqs client..", err)
		return nil, err
	}
	a.integrationsAutoMergeAccountsSqsClient = integrationsAutoMergeAccountsSqsClient
	return a, nil
}

func (r *Retriever) ConsumeSQSEvent(lCtx context.Context, events *events.SQSEvent) error {
	log.Debug("Event: ", events)
	deadLine, _ := lCtx.Deadline()
	deadLine = deadLine.Add(-10 * time.Second)
	ctx, _ := context.WithDeadline(lCtx, deadLine)
	if len(events.Records) > 1 {
		log.Errorf("  ERROR: Batch Size > 1")
		return nil
	}
	record := events.Records[0]
	retrieverScheduleMsg := &entities.IntegrationScheduleSQSMessage{}
	err := json.Unmarshal([]byte(record.Body), retrieverScheduleMsg)
	if err != nil {
		log.Error("invalid json in message.", record.Body)
	}
	var ownerID string
	if !r.canProceed(*retrieverScheduleMsg, &ownerID) {
		log.Errorf(" Can not get lock on retrieve, ignoring this message   %v,    %v", *retrieverScheduleMsg, err)
	} else {
		defer r.postDownload(ctx, ownerID, retrieverScheduleMsg)
		log.Info("Using retriever with owner %s..", ownerID)
		if totalCustomersStaged, err := r.retrieve(ctx, *retrieverScheduleMsg); err != nil {
			log.Errorf(" Error retrieiving  %v,    %v", *retrieverScheduleMsg, err)
		} else if totalCustomersStaged > 0 {
			r.sqsForward(ctx, retrieverScheduleMsg.CompanyID, retrieverScheduleMsg.SyncEntity, retrieverScheduleMsg.IntegrationID, retrieverScheduleMsg.RequestedAt)
		}
		log.Info("Done with one sqs record..")
	}
	return nil
}

func (r *Retriever) retrieve(ctx context.Context, message entities.IntegrationScheduleSQSMessage) (int, error) {
	log.Infof("Retrieveing data for the integration... %v", message)
	return r.forward(ctx, message)
}

func (r *Retriever) postDownload(ctx context.Context, ownerID string, message *entities.IntegrationScheduleSQSMessage) {
	r.db.SetIntegrationDataLastSynced(ctx,
		dal.SetIntegrationDataLastSyncedParams{
			CompanyID: message.CompanyID,
			Uid:       uuid.NullUUID{UUID: message.IntegrationID, Valid: true},
			LastDataSynced: sql.NullTime{
				Time:  message.RequestedAt,
				Valid: true,
			},
		},
	)
	r.release(ownerID, *message)
}
func (r *Retriever) ShutDown(ctx context.Context) {
	r.pgxConn.Close(ctx)
}
