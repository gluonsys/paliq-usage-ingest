package usage_aggregation_scheduler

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
)

type AggregationScheduler struct {
	db             *dal.Queries
	aggregatorSQS  *sqs_lib.SqsClient
	pgxConn        *pgx.Conn
	jcClient       *job_control.JobControlClient
	windowWidthHrs int
}

func NewAggregationScheduler(ctx context.Context, cfg *configs.Config, opts ...func(s *AggregationScheduler)) (*AggregationScheduler, error) {
	log.Info("Starting NewAggregationScheduler constructor..")
	a := &AggregationScheduler{}
	a.windowWidthHrs = cfg.AggregationBackSweepWindowWidthHrs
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
		log.Error("Could not initialize AggregationScheduler: : Failed connecting to Postgres App DB", err)
		return nil, err
	}
	queries := dal.New(pgxConn)
	a.db = queries
	aggregatorSQS, err := sqs_lib.NewSqsClient(cfg.AggregationSchedulerOutSQSName, cfg.Region)
	if err != nil {
		log.Error("Could not initialize AggregationScheduler: : Failed to setup SQS Client", err)
		return nil, err
	}
	a.aggregatorSQS = aggregatorSQS
	a.pgxConn = pgxConn
	return a, nil
}

func (a *AggregationScheduler) Handle(ctx context.Context) {
	companies, err := a.db.ListCompanies(ctx)
	errorCount := 0
	successCount := 0
	if err != nil {
		log.Error("Error with ListCompanies ....", err)
	}
	for i, company := range companies {
		log.Infof("company: %d  %v", i, company)
		meters, err := a.db.GetAllMetersByCompany(ctx, company.ID)
		if err != nil {
			log.Errorf("Error with ListServiceMeters for companyID: %d   %v", company.ID, err)
			continue
		}
		meterGroupToAggregationScheduleSQSMessage := map[string]*entities.AggregationScheduleSQSMessage{}
		for _, meter := range meters {
			meterGroup := meter.MeterGroup
			if strings.TrimSpace(meter.MeterGroup) != "" {
				meterGroup = meter.MeterGroup
			} else {
				continue
			}
			aggregationScheduleSQSMessage, present := meterGroupToAggregationScheduleSQSMessage[meterGroup]
			if !present {
				var serviceMeterKeys []entities.ServiceMeterKey
				serviceMeterKey, err := toServiceMeterKey(meter)
				if err != nil {
					log.Errorf("Error with Service Meter ....%v,    %v", meter, err)
					continue
				}
				serviceMeterKeys = append(serviceMeterKeys, serviceMeterKey)
				aggregationScheduleSQSMessage = &entities.AggregationScheduleSQSMessage{CompanyID: company.ID, MeterGroup: meterGroup, MetricSourceFormat: entities.MetricSourcePaliqFormat}
				aggregationScheduleSQSMessage.MeterKeys = serviceMeterKeys
				meterGroupToAggregationScheduleSQSMessage[meterGroup] = aggregationScheduleSQSMessage
			} else {
				serviceMeterKey, err := toServiceMeterKey(meter)
				if err != nil {
					log.Errorf("Error with Service Meter ....%v,    %v", meter, err)
					continue
				}
				aggregationScheduleSQSMessage.MeterKeys =
					append(aggregationScheduleSQSMessage.MeterKeys, serviceMeterKey)
			}
			log.Infof("MeterKeys-->:%v", aggregationScheduleSQSMessage.MeterKeys)
		}

		for meterGroup, aggregationScheduleSQSMessage := range meterGroupToAggregationScheduleSQSMessage {
			beginAt, endAt := a.getNextTimeWindow(aggregationScheduleSQSMessage.CompanyID, meterGroup)
			aggregationScheduleSQSMessage.BeginAt = beginAt
			aggregationScheduleSQSMessage.EndAt = endAt
			log.Infof(" Sending aggregator job for companyID:%d,  meterGroup:%s, from:%s to  %s ",
				aggregationScheduleSQSMessage.CompanyID, aggregationScheduleSQSMessage.MeterGroup,
				aggregationScheduleSQSMessage.BeginAt.String(), aggregationScheduleSQSMessage.EndAt.String())
			err = a.sendToAggregator(*aggregationScheduleSQSMessage)
			if err != nil {
				log.Errorf("Couldn't send service meter .. %v,  %v", aggregationScheduleSQSMessage, err)
				errorCount++
			} else {
				successCount++
			}
		}
	}
	log.Infof("Done sending eligible aggregation schedules to the aggregator queue.. successCount:%d, errorCount:%d", successCount, errorCount)
}

func toServiceMeterKey(meter dal.Meter) (entities.ServiceMeterKey, error) {
	serviceMeterKey := entities.ServiceMeterKey{
		Uid:         meter.Uid.UUID.String(),
		MeterGroup:  meter.MeterGroup,
		MeterKey:    meter.MeterKey,
		Status:      meter.Status,
		Aggregation: meter.Aggregation,
		AggregateOn: meter.AggregateOn,
	}
	var groupBy []entities.TypedDef
	var err error

	if meter.GroupBy.Bytes != nil && len(meter.GroupBy.Bytes) > 0 {
		err = json.Unmarshal(meter.GroupBy.Bytes, &groupBy)
		if err == nil {
			serviceMeterKey.GroupBy = func(groupBy []entities.TypedDef) []string {
				var rv []string
				for _, typeDef := range groupBy {
					rv = append(rv, typeDef.Name)
				}
				return rv
			}(groupBy)
		} else {
			log.Infof("GroupBY-->: %v", string(meter.GroupBy.Bytes))
		}
	}

	return serviceMeterKey, err
}

func (a *AggregationScheduler) sendToAggregator(aggregationScheduleSQSMessage entities.AggregationScheduleSQSMessage) error {
	log.Infof("Aggregating Schedules... %s", fmt.Sprintln(aggregationScheduleSQSMessage))
	msgBytes, err := json.Marshal(aggregationScheduleSQSMessage)
	if err != nil {
		return err
	}
	return a.aggregatorSQS.SendMessage(string(msgBytes))
}

func (a *AggregationScheduler) ShutDown(ctx context.Context) {
	a.pgxConn.Close(ctx)
}
