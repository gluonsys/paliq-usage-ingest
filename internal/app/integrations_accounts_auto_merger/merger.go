package integrations_accounts_auto_merger

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/aws/aws-lambda-go/events"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

type AccountsAutoMerger struct {
	db       *dal.Queries
	pgxConn  *pgx.Conn
	jcClient *job_control.JobControlClient
}

func NewAccountsAutoMerger(ctx context.Context, c *configs.Config, opts ...func(s *AccountsAutoMerger)) (*AccountsAutoMerger, error) {
	cfg := configs.GetConfig()
	log.Info("NewAccountsAutoMerger, and cfg is ", cfg)
	iDl := &AccountsAutoMerger{}
	for _, opt := range opts {
		opt(iDl)
	}
	jcClient, err := job_control.NewJobControlClient(c.JobControlTable, c.Region)
	if err != nil {
		log.Error("Could not initialize the TypedJob Control client..", err)
		return nil, err
	}
	iDl.jcClient = jcClient

	dbPassword, err := utils.GetParameterWithDecryption(cfg.DbPasswordStore)
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, dbPassword, strings.Split(cfg.DbUrl, ":")[0], cfg.DbPort, cfg.DbName)

	pgxConn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		log.Error("Could not initialize accounts auto merger: : Failed connecting to Postgres App DB", err)
		return nil, err
	}
	iDl.pgxConn = pgxConn
	queries := dal.New(pgxConn)
	iDl.db = queries
	log.Infof("Done NewAccountsAutoMerger")
	return iDl, nil
}

func (f *AccountsAutoMerger) ConsumeSQSEvent(lCtx context.Context, events *events.SQSEvent) error {
	log.Debug("Event: ", events)
	deadLine, _ := lCtx.Deadline()
	deadLine = deadLine.Add(-10 * time.Second)
	ctx, _ := context.WithDeadline(lCtx, deadLine)
	if len(events.Records) > 1 {
		log.Errorf("  ERROR: Batch Size > 1")
		return nil
	}
	record := events.Records[0]
	integrationAccountsAutoMergeMsg := &entities.IntegrationsAutoMergeAccountsSQSMessage{}
	err := json.Unmarshal([]byte(record.Body), integrationAccountsAutoMergeMsg)
	if err != nil {
		log.Error("invalid json in message.", record.Body)
	}
	var ownerID string
	if !f.canProceed(*integrationAccountsAutoMergeMsg, &ownerID) {
		log.Errorf(" Can not get lock on retrieve, ignoring this message   %v,    %v", *integrationAccountsAutoMergeMsg, err)
	} else {
		defer f.postMerge(ctx, ownerID, integrationAccountsAutoMergeMsg)
		f.merge(ctx, integrationAccountsAutoMergeMsg.CompanyID, integrationAccountsAutoMergeMsg.SyncEntity, integrationAccountsAutoMergeMsg.RequestedAt)
		log.Info("Done with one sqs record..")
	}
	return nil
}

func (f *AccountsAutoMerger) merge(ctx context.Context, companyID int64, syncEntity string, requestedAt time.Time) {
	log.Infof("Starting merging %s for company :%d, requestedAt :%v  ", syncEntity, companyID, requestedAt)
	var err error
	switch syncEntity {
	case utils.SyncEntityAccountId:
		err = f.db.IntegrationAccountsIdMerge(ctx, int32(companyID))
	case utils.SyncEntityAccount:
		err = f.db.IntegrationAccountsMerge(ctx, int32(companyID))
	case utils.SyncEntityPayment:
		err = f.db.IntegrationPaymentsMerge(ctx, int32(companyID))
	}
	if err != nil {
		log.Errorf("Error merging %s for company %d,  %v", syncEntity, companyID, err)
	}
	log.Infof("Done merging %s for company :%d, requestedAt :%v  ", syncEntity, companyID, requestedAt)
}

func (f *AccountsAutoMerger) postMerge(ctx context.Context, ownerID string, message *entities.IntegrationsAutoMergeAccountsSQSMessage) {
	f.db.SetIntegrationAccountsLastMerged(ctx,
		dal.SetIntegrationAccountsLastMergedParams{
			CompanyID: message.CompanyID,
		},
	)
	f.release(ownerID, *message)
}

func (f *AccountsAutoMerger) Shutdown(ctx context.Context) {
	f.pgxConn.Close(ctx)
}
