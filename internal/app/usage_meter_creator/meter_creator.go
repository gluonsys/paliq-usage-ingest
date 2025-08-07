package usage_meter_creator

import (
	"context"
	"fmt"
	"github.com/jackc/pgtype"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"paliq-usage/internal/pkg/sqs_lib"
	"paliq-usage/internal/pkg/tsdb"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

const (
	metricTypeAttributeKey = "metricType"
	metricTemporalityKey   = "metricTemporality"
	metricValueKey         = "value"
)

const (
	querySelectMetersTs = `
	SELECT distinct meter_group, meter_key 
	FROM usages 
	WHERE time >= $1 
	and company_id = $2
	and attributes ->> 'value' is not null`

	querySelectMetersRds = `
	SELECT distinct meter_group, meter_key 
	FROM usages 
	WHERE bucket >= $1 
	and company_id = $2
	and attributes ->> 'value' is not null`

	querySelectAttributesTs = `
	SELECT attributes 
	FROM usages
	WHERE time >= $1 
	and company_id = $2 
	and meter_group = $3 
	and meter_key = $4
	and attributes ->> 'value' is not null
	ORDER BY time desc
	LIMIT 1`

	querySelectAttributesRds = `
	SELECT attributes 
	FROM usages
	WHERE bucket >= $1 
	and company_id = $2 
	and meter_group = $3 
	and meter_key = $4
	and attributes ->> 'value' is not null
	ORDER BY time desc
	LIMIT 1`
)

type MeterCreator struct {
	db             *dal.Queries
	pgxConn        *pgx.Conn
	tsdbClient     *tsdb.TsdbClient
	retrySqsClient *sqs_lib.SqsClient
	jcClient       *job_control.JobControlClient
}

func NewMeterCreator(ctx context.Context, cfg *configs.Config) (*MeterCreator, error) {
	a := &MeterCreator{}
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
	return a, nil
}

func (a *MeterCreator) Handle(ctx context.Context) {
	now := time.Now()
	checkEventAfter := now.AddDate(0, 0, -30)

	companyIDs, err := a.GetCompanies(ctx)
	if err != nil {
		log.Error("Error with ListCompanies ....", err)
	}
	for _, companyID := range companyIDs {
		_ = a.CreateMetersAsNeeded(ctx, companyID, checkEventAfter)
	}
}

func (a *MeterCreator) GetCompanies(ctx context.Context) ([]int64, error) {
	var companyIDs []int64
	now := time.Now()

	companies, err := a.db.ListCompanies(ctx)
	if err != nil {
		return nil, err
	}
	for i, company := range companies {
		if company.LicenseExpiryDate.Valid && company.LicenseExpiryDate.Time.Before(now) {
			log.Infof("Skipping company: %v, license expiried", company.Name)
			continue
		}
		log.Infof("company: %d  %v", i, company)
		companyIDs = append(companyIDs, company.ID)
	}
	return companyIDs, nil
}

type Key [2]string

func (a *MeterCreator) CreateMetersAsNeeded(ctx context.Context, companyID int64, timeAfter time.Time) error {
	currentMeters, err := a.db.GetAllMetersByCompany(ctx, companyID)
	if err != nil {
		log.Errorf("GetAllMetersByCompany: companyID %d, error %v", companyID, err)
		return err
	}
	log.Infof(" GetAllMetersByCompany: got %d records", len(currentMeters))

	currentMeterMap := make(map[Key]struct{})
	for _, meter := range currentMeters {
		currentMeterMap[Key{meter.MeterGroup, meter.MeterKey}] = struct{}{}
	}

	newMeters, err := a.GetNewMeters(ctx, timeAfter, companyID, currentMeterMap)
	if err != nil {
		return err
	}
	log.Infof("GetNewMeters: got %d records", len(newMeters))

	for _, newMeter := range newMeters {
		_ = a.AddMeter(ctx, newMeter)
	}
	return nil
}

func (a *MeterCreator) GetMeterEvents(ctx context.Context, timeAfter time.Time, companyID int64) ([]*entities.Meter, error) {
	selectQuery := querySelectMetersTs
	if a.tsdbClient.TsdbOnRds {
		selectQuery = querySelectMetersRds
	}
	rows, err := a.tsdbClient.Query(ctx, selectQuery, timeAfter, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []*entities.Meter
	for rows.Next() {
		columns, err := rows.Values()
		if err != nil {
			return nil, err
		}

		var i entities.Meter
		i.CompanyID = companyID
		i.MeterGroup = columns[0].(string)
		if columns[1] == nil {
			i.MeterKey = i.MeterGroup
		} else {
			i.MeterKey = columns[1].(string)
		}
		i.IsOtlp = false
		i.AggregateOn = "value"
		i.Aggregation = "count"
		i.GroupBy = make([]entities.MeterGroupBy, 0)

		items = append(items, &i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (a *MeterCreator) GetMeterAttributes(ctx context.Context, timeAfter time.Time, meter *entities.Meter) ([]map[string]interface{}, error) {
	selectQuery := querySelectAttributesTs
	if a.tsdbClient.TsdbOnRds {
		selectQuery = querySelectAttributesRds
	}
	rows, err := a.tsdbClient.Query(ctx, selectQuery, timeAfter, meter.CompanyID, meter.MeterGroup, meter.MeterKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []map[string]interface{}
	for rows.Next() {
		columns, err := rows.Values()
		if err != nil {
			log.Errorf("NewMeter : attribute row [%v, %v] error %v", meter.MeterGroup, meter.MeterKey, err)
			return nil, err
		}
		if columns[0] == nil {
			continue
		}

		i := columns[0].(map[string]interface{})
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (a *MeterCreator) GetNewMeters(ctx context.Context, timeAfter time.Time, companyID int64, currentMeterMap map[Key]struct{}) ([]*entities.Meter, error) {
	var meters []*entities.Meter

	meterEvents, err := a.GetMeterEvents(ctx, timeAfter, companyID)
	if err != nil {
		log.Errorf("GetNewMeters selectMeters %v", err)
		return nil, err
	}

	for _, meter := range meterEvents {
		log.Infof("GetEventMeters: got [%v, %v]", meter.MeterGroup, meter.MeterKey)
		if _, ok := currentMeterMap[Key{meter.MeterGroup, meter.MeterKey}]; !ok {
			meters = append(meters, meter)
		} else {
			log.Infof(" GetEventMeters: skipping [%v, %v]", meter.MeterGroup, meter.MeterKey)
		}
	}

	for i := range meters {
		meter := meters[i]
		attributeRows, err := a.GetMeterAttributes(ctx, timeAfter, meter)
		if err != nil {
			log.Errorf("NewMeter : attributes [%v, %v] error %v", meter.MeterGroup, meter.MeterKey, err)
			continue
		}
		for _, attributeMap := range attributeRows {
			_, f1 := attributeMap[utils.FileMinTimeStamp]
			_, f2 := attributeMap[utils.FileMaxTimeStamp]

			if f1 && f2 {
				continue
			}

			t, mt := attributeMap[metricTypeAttributeKey]
			_, te := attributeMap[metricTemporalityKey]
			meter.IsOtlp = mt && te
			meter.AggregateOn = metricValueKey
			if meter.IsOtlp {
				if t.(string) == "Sum" {
					meter.Aggregation = "sum"
				}
			} else {
				meter.Aggregation = "sum"
			}
			for attribute := range attributeMap {
				if attribute == metricValueKey {
					continue
				}
				if meter.IsOtlp && (attribute == metricTypeAttributeKey || attribute == metricTemporalityKey) {
					continue
				}
				if !meter.IsOtlp && (attribute == utils.FileMinTimeStamp || attribute == utils.FileMaxTimeStamp) {
					continue
				}
				meter.GroupBy = append(meter.GroupBy, entities.MeterGroupBy{Name: attribute})
			}
		}
	}

	return meters, nil
}

func (a *MeterCreator) AddMeter(ctx context.Context, meter *entities.Meter) error {
	addMeterParams := dal.AddMeterParams{
		CompanyID:   meter.CompanyID,
		MeterKey:    meter.MeterKey,
		MeterGroup:  meter.MeterGroup,
		Aggregation: meter.Aggregation,
		AggregateOn: meter.AggregateOn,
		GroupBy:     pgtype.JSONB{},
		IsOtlp:      meter.IsOtlp,
	}
	err := addMeterParams.GroupBy.Set(meter.GroupBy)
	if err != nil {
		log.Errorf(" CreateMeter GroupBy: %v, error %v", meter.GroupBy, err)
	}
	err = a.db.AddMeter(ctx, addMeterParams)
	if err != nil {
		log.Errorf(" CreateMeter AddMeter %v error: %v", addMeterParams, err)
		return err
	}
	log.Infof("CreateMeter AddedMeter %v", addMeterParams)
	return nil
}

func (a *MeterCreator) ShutDown(ctx context.Context) {
	a.pgxConn.Close(ctx)
	a.tsdbClient.Close(ctx)
}
