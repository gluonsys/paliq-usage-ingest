package usage_meter_creator_scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"paliq-usage/internal/pkg/sqs_lib"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

type MeterCreateScheduler struct {
	db         *dal.Queries
	creatorSQS *sqs_lib.SqsClient
	pgxConn    *pgx.Conn
	jcClient   *job_control.JobControlClient
}

func NewMeterCreatorScheduler(ctx context.Context, cfg *configs.Config) (*MeterCreateScheduler, error) {
	log.Info("Starting NewAggregationScheduler constructor..")
	a := &MeterCreateScheduler{}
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
		log.Error("Could not initialize MeterCreatorScheduler: : Failed connecting to Postgres App DB", err)
		return nil, err
	}
	queries := dal.New(pgxConn)
	a.db = queries
	creatorSQS, err := sqs_lib.NewSqsClient(cfg.MeterCreatorSchedulerOutSQSName, cfg.Region)
	if err != nil {
		log.Error("Could not initialize MeterCreatorScheduler: : Failed to setup SQS Client", err)
		return nil, err
	}
	a.creatorSQS = creatorSQS
	a.pgxConn = pgxConn
	return a, nil
}

func (a *MeterCreateScheduler) Handle(ctx context.Context) {
	now := time.Now()
	checkEventAfter := now.AddDate(0, 0, -30)

	companies, err := a.db.ListCompanies(ctx)
	errorCount := 0
	successCount := 0
	if err != nil {
		log.Error("Error with ListCompanies ....", err)
	}
	for i, company := range companies {
		if company.LicenseExpiryDate.Valid && company.LicenseExpiryDate.Time.Before(now) {
			continue
		}
		log.Infof("company: %d  %v", i, company)
		scheduleSQSMessage := entities.CreateMeterScheduleSQSMessage{
			CompanyID:       company.ID,
			CheckEventAfter: checkEventAfter,
		}
		log.Infof(" Sending crete meters job %v", scheduleSQSMessage)
		err = a.sendMessage(scheduleSQSMessage)
		if err != nil {
			log.Errorf("Couldn't send create meters .. %v,  %v", scheduleSQSMessage, err)
			errorCount++
		} else {
			successCount++
		}
	}
	log.Infof("Done sending eligible schedules to the creator queue.. successCount:%d, errorCount:%d", successCount, errorCount)
}

func (a *MeterCreateScheduler) sendMessage(scheduleSQSMessage entities.CreateMeterScheduleSQSMessage) error {
	log.Infof("Schedules... %s", fmt.Sprintln(scheduleSQSMessage))
	msgBytes, err := json.Marshal(scheduleSQSMessage)
	if err != nil {
		return err
	}
	return a.creatorSQS.SendMessage(string(msgBytes))
}

func (a *MeterCreateScheduler) ShutDown(ctx context.Context) {
	_ = a.pgxConn.Close(ctx)
}
