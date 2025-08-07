package tsdb

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

type TsdbClient struct {
	pool      *pgxpool.Pool
	TsdbOnRds bool
}

const (
	sum                 = "sum"
	count               = "count"
	unique              = "unique"
	attributeNamePrefix = "attrib_"
)

var aggregationTypeMap = map[string]string{
	sum:    "sum",
	count:  "count",
	unique: "",
}

// NewTsdbClient creates a single connection client.
func NewTsdbClient(ctx context.Context, host, username, passwdStore, port, db string, tsdbOnRds bool) (*TsdbClient, error) {
	log.Infof("1 NewTsdbClient ")
	if password, err := utils.GetParameterWithDecryption(passwdStore); err != nil {
		return nil, err
	} else {
		log.Infof("2 NewTsdbClient ")
		connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", username, password, host, port, db)
		pgxConfig, err := pgxpool.ParseConfig(connStr)
		if err != nil {
			log.Errorf(" parsing connection string.. %v", err)
			return nil, err
		}
		log.Infof("3 NewTsdbClient ")
		pgxConfig.MaxConns = 2
		pgxConfig.MinConns = 1
		pgxConfig.MaxConnLifetime = 5 * time.Minute
		pgxConfig.MaxConnIdleTime = 3 * time.Minute
		pgxConfig.AfterRelease = func(conn *pgx.Conn) bool {
			log.Infof(" releasing connection to pool.. ")
			return true
		}
		pgxConfig.BeforeAcquire = func(ctx context.Context, conn *pgx.Conn) bool {
			log.Infof(" Aquiring connection from pool.. ")
			return true
		}
		pgxConfig.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
			log.Infof(" Creating connection in pool.. ")
			return nil
		}
		pool, err := pgxpool.ConnectConfig(ctx, pgxConfig)
		if err != nil {
			return nil, err
		}
		client := &TsdbClient{pool: pool, TsdbOnRds: tsdbOnRds}
		log.Infof("4 NewTsdbClient ")
		return client, nil
	}
}

func (c *TsdbClient) InsertMetrics(ctx context.Context, rows []*entities.MetricRecord) error {
	batch := &pgx.Batch{}
	rowsAffected := int64(0)
	for i, r := range rows {
		var metricGroup *string
		r = rows[i]
		if r.MeterGroup != nil {
			metricGroup = r.MeterGroup
		} else if r.MeterKey != nil {
			metricGroup = r.MeterKey
		} else {
			continue
		}
		attributes, _ := json.Marshal(r.Attributes)

		insertQuery := queryInsertMetrics
		if c.TsdbOnRds {
			insertQuery = queryRdsInsertMetrics
		}
		batch.Queue(insertQuery, r.Time, r.EventID, r.CompanyID, r.ExternalCustomerID, metricGroup, r.MeterKey, string(attributes))
	}
	tx, err := c.pool.Acquire(ctx)

	if err != nil {
		log.Errorf("Unable to create a transaction for statements in batch queue %v\n", err)
		return err
	}
	defer tx.Release()
	br := tx.SendBatch(ctx, batch)
	defer br.Close()
	for _, row := range rows {
		cTag, err := br.Exec()
		rowsAffected += cTag.RowsAffected()
		if err != nil {
			log.Errorf("Unable to execute statements in batch queue %v , row errored out first is %v\n", row, err)
			return err
		}
	}

	log.Info("Executed Batch, with rows affected ", rowsAffected)
	return nil
}

// GetMetricsAggregated  is sent beginAt rounded down to the nearest hr, and  endAt rounded up to the nearest hr.
// 1:45PM to 2:45PM is sent as 1PM to 3 PM.
// It does not do this rounding off itself, and will go ahead and use whatever window is given to it.
func (c *TsdbClient) GetMetricsAggregated(ctx context.Context, companyID int64, meterGroup, meterKey string, metricSourceFormat entities.MetricSourceFormatType, aggregation, aggregateOnIn string, groupBy []string, beginAt, endAt time.Time) ([]entities.AggregatedMetric, error) {
	groupByAttributeCount := len(groupBy)
	columnsCount := groupByAttributeCount + 3
	groupBySelectClause := ""
	groupByClause := ""
	aggregateOn := strings.ToLower(strings.TrimSpace(aggregateOnIn))
	if groupByAttributeCount > 0 {
		for _, groupByAttribute := range groupBy {
			groupByAttribute = strings.ToLower(strings.TrimSpace(groupByAttribute))
			groupBySelectClause = groupBySelectClause + ", attributes#>>'{" + groupByAttribute + "}' " + prefixAttributeName(groupByAttribute)
			groupByClause = groupByClause + "," + prefixAttributeName(groupByAttribute)
		}
	}
	aggregationClause := ",(" + aggregationTypeMap[strings.ToLower(aggregation)]
	if strings.ToLower(aggregation) == sum {
		aggregationClause = aggregationClause + "((attributes->>'" + aggregateOn + "')::double precision))::double precision"
	} else if strings.ToLower(aggregation) == unique {
		aggregationClause = aggregationClause + "(attributes->>'" + aggregateOn + "')) as uniqueAttribute, 1::double precision "
		groupByClause = groupByClause + ", uniqueAttribute"
		columnsCount++ // Because we added an extra hard coded column with value 1.
	} else if strings.ToLower(aggregation) == count {
		aggregationClause = aggregationClause + "(attributes->>'" + aggregateOn + "'))::double precision"
	}

	var aggregatedMetrics []entities.AggregatedMetric

	queryDb := func() (pgx.Rows, error) {
		selectClause := queryGetMetricsSelectClause
		if c.TsdbOnRds {
			selectClause = queryRdsGetMetricsSelectClause
		}
		if metricSourceFormat == entities.MetricSourceOTLPFormat {
			query := fmt.Sprintf(selectClause, groupBySelectClause, aggregationClause, queryGetMetricsFilterByMeterKeyClause, groupByClause)
			log.Infof("Aggregator Query:%s  metricSourceFormat: %s with Params: begin:%v end:%v company:%d meterGroup:%s  meterKey:%s", query, metricSourceFormat, beginAt, endAt, companyID, meterGroup, meterKey)

			return c.pool.Query(ctx, query, beginAt, endAt, companyID, meterGroup, meterKey)
		} else {
			query := fmt.Sprintf(selectClause, groupBySelectClause, aggregationClause, "", groupByClause)
			log.Infof("Aggregator Query:%s  metricSourceFormat: %s with Params: begin:%v end:%v company:%d meterGroup:%s  meterKey:%s", query, metricSourceFormat, beginAt, endAt, companyID, meterGroup, meterKey)

			return c.pool.Query(ctx, query, beginAt, endAt, companyID, meterGroup)
		}
	}

	rows, err := queryDb()

	if err != nil {
		log.Errorf("c.pool.Query %v", err)
		return nil, err
	}

	//TODO Cleanup and add constants for column indices.
	for rows.Next() {
		var aggregatedMetric entities.AggregatedMetric
		columns, err := rows.Values()
		if err != nil {
			return nil, err
		}
		if columns[columnsCount-1] == nil {
			continue
		}
		if aggregation == unique && columns[columnsCount-2] == nil { // Records with null values for the attribute to apply unique on dropped.
			continue
		}
		aggregatedMetric.BeginAt = columns[0].(time.Time)
		aggregatedMetric.EndAt = aggregatedMetric.BeginAt.Add(899 * time.Second)
		aggregatedMetric.CompanyID = companyID
		aggregatedMetric.MeterGroup = meterGroup
		aggregatedMetric.MeterKey = meterKey
		aggregatedMetric.ExternalCustomerID = columns[1].(string)
		if err != nil {
			return nil, err
		}

		aggregatedMetric.AggregateValue = columns[columnsCount-1].(float64)
		if groupByAttributeCount > 0 {
			groupByMap := make(map[string]string)
			for i, groupByAttribute := range groupBy {
				groupByAttribute = strings.ToLower(strings.TrimSpace(groupByAttribute))
				if columns[2+i] != nil {
					groupByMap[groupByAttribute] = columns[2+i].(string)
				}
			}
			aggregatedMetric.GroupBy = groupByMap
		}
		aggregatedMetrics = append(aggregatedMetrics, aggregatedMetric)
	}

	return aggregatedMetrics, nil
}

func (c *TsdbClient) Close(ctx context.Context) {
	c.pool.Close()
}

func prefixAttributeName(attributeName string) string {
	return fmt.Sprintf("%s%s", attributeNamePrefix, attributeName)
}

func (c *TsdbClient) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	return c.pool.Query(ctx, sql, args...)
}
