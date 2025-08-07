package usage_aggregator

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/lambda"
	"github.com/aws/aws-sdk-go/service/lambda/lambdaiface"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/app/reconciliation_scheduler"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"paliq-usage/internal/pkg/sqs_lib"
	"paliq-usage/internal/pkg/tsdb"
	"paliq-usage/internal/pkg/utils"
	"strconv"
	"strings"
	"time"
)

// TODO this can be made a file export and copy later. Export from TimeScale to a file and
// import the file into postgres customer usages table.

const (
	roundDownByHours = 0
	roundUpByHours   = 1
)

type Aggregator struct {
	db                               *dal.Queries
	pgxConn                          *pgx.Conn
	tsdbClient                       *tsdb.TsdbClient
	retrySqsClient                   *sqs_lib.SqsClient
	jcClient                         *job_control.JobControlClient
	windowWidthHrs                   int
	isAdhoc                          bool
	lambdaClient                     lambdaiface.LambdaAPI
	ReconciliationSchedulerLambdaArn string
}

func NewAggregator(ctx context.Context, cfg *configs.Config, opts ...func(s *Aggregator)) (*Aggregator, error) {
	a := &Aggregator{}
	a.isAdhoc = cfg.IsAdhocAggregator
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
		log.Error("Could not initialize Aggregator: : Failed connecting to Postgres App DB", err)
		return nil, err
	}
	a.pgxConn = pgxConn
	queries := dal.New(pgxConn)
	a.db = queries
	tsdbOnRds := false
	if cfg.TsdbOnRds == 1 {
		tsdbOnRds = true
		log.Infof(" TSDB on RDS")
	}
	tsdbClient, err := tsdb.NewTsdbClient(ctx, cfg.TsdbHost, cfg.TsdbUser, cfg.TsdbPasswordStore, cfg.TsdbPort, cfg.TsdbDatabase, tsdbOnRds)
	if err != nil {
		log.Error("Could not initialize Aggregator: : Failed connecting to Timescale DB", err)
		return nil, err
	}
	a.tsdbClient = tsdbClient
	a.windowWidthHrs = cfg.AggregationBackSweepWindowWidthHrs
	a.ReconciliationSchedulerLambdaArn = cfg.ReconciliationSchedulerLambdaArn
	if a.lambdaClient == nil {
		sess := session.Must(session.NewSessionWithOptions(session.Options{
			SharedConfigState: session.SharedConfigEnable,
		}))
		client := lambda.New(sess, &aws.Config{Region: &cfg.Region})
		a.lambdaClient = client
	}
	return a, nil
}

func (a *Aggregator) ConsumeSQSEvent(lCtx context.Context, events *events.SQSEvent) error {
	log.Debug("Event: ", events)
	deadLine, _ := lCtx.Deadline()
	deadLine = deadLine.Add(-10 * time.Second)
	ctx, _ := context.WithDeadline(lCtx, deadLine)
	if len(events.Records) > 1 {
		log.Errorf("  ERROR: Batch Size > 1")
		return nil
	}
	record := events.Records[0]
	aggregationScheduleMsg := &entities.AggregationScheduleSQSMessage{}
	err := json.Unmarshal([]byte(record.Body), aggregationScheduleMsg)
	if err != nil {
		log.Error("invalid json in message.", record.Body)
	}
	var ownerID string
	if !a.canProceed(*aggregationScheduleMsg, &ownerID) {
		//a.addToRetryQueue(*aggregationScheduleMsg)
	} else {
		defer a.release(ownerID, *aggregationScheduleMsg)
		log.Info("Using aggregator..")
		if err = a.aggregate(ctx, *aggregationScheduleMsg); err != nil {
			log.Errorf(" Error aggregating  %v,    %v", *aggregationScheduleMsg, err)
		} else if !a.isAdhoc {
			a.updateAggregateTimeWindow(
				aggregationScheduleMsg.CompanyID, aggregationScheduleMsg.MeterGroup,
				aggregationScheduleMsg.BeginAt.Add(1*time.Hour), aggregationScheduleMsg.EndAt.Add(1*time.Hour),
			)
		}
		a.scheduleReconciliation(aggregationScheduleMsg.CompanyID)
		log.Info("Done with one sqs record using regular aggregator..")
	}

	return nil
}

// This uses the Postgres/TimeScale's jsonb, group by etc to calculate the aggregates.
func (a *Aggregator) aggregate(ctx context.Context, message entities.AggregationScheduleSQSMessage) error {
	for _, metricKey := range message.MeterKeys {
		log.Infof(" Querying for metrics:  %v", metricKey)
		beginAt := utils.RoundDownToHours(message.BeginAt, roundDownByHours)
		endAt := utils.RoundUpToHours(message.EndAt, roundUpByHours)
		aggregatedMetrics, err :=
			a.tsdbClient.GetMetricsAggregated(ctx,
				message.CompanyID, message.MeterGroup, metricKey.MeterKey,
				message.MetricSourceFormat, metricKey.Aggregation, metricKey.AggregateOn,
				metricKey.GroupBy,
				beginAt, endAt,
			)
		if err == nil {
			log.Infof(" Calling updateUSage for meterKey, length: %s, %d", metricKey.MeterKey, len(aggregatedMetrics))
			if err = a.updateUsage(ctx, metricKey.MeterKey, aggregatedMetrics, beginAt, endAt); err != nil {
				log.Errorf("aggregate:updateUsage: %v", err)
				return err
			}
		} else {
			log.Errorf("aggregate error: %v", err)
			return err
		}
	}
	return nil
}

func (a *Aggregator) scheduleReconciliation(companyID int64) {
	log.Infof("Begin sending to reconciliation scheduler for company: %d", companyID)
	companyIDString := strconv.FormatInt(companyID, 10)
	companyEvent := reconciliation_scheduler.CompanyEvent{CompanyID: &companyIDString}
	companyEventJson, _ := json.Marshal(companyEvent)
	result, err := a.lambdaClient.Invoke(&lambda.InvokeInput{FunctionName: &a.ReconciliationSchedulerLambdaArn,
		Payload: companyEventJson})
	if err == nil {
		log.Infof(" companyID %d, result: %d", companyID, result.StatusCode)
	}
	log.Infof("Done sending to reconciliation scheduler for company: %d", companyID)
}
func (a *Aggregator) ShutDown(ctx context.Context) {
	a.pgxConn.Close(ctx)
	a.tsdbClient.Close(ctx)
}
