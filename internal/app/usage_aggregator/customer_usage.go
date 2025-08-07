package usage_aggregator

import (
	"context"
	"database/sql"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"sort"
	"strings"
	"time"
)

// all customerMetrics are for the same company, and a service's  single meter key.
func (a *Aggregator) updateUsage(ctx context.Context, meterKey string, customerMetrics []entities.AggregatedMetric, beginAt, endAt time.Time) error {
	var insertUsageParamsArray []dal.UpsertCustomerUsagesParams
	if len(customerMetrics) == 0 {
		return nil
	} else {
		log.Infof(" updateUsage: meterKey:%s number of metrics:%d ", meterKey, len(customerMetrics))
	}
	companyID := customerMetrics[0].CompanyID
	now := time.Now()
	for _, metric := range customerMetrics {
		insertUsageParams := dal.UpsertCustomerUsagesParams{
			CompanyID:          metric.CompanyID,
			ExternalCustomerID: metric.ExternalCustomerID,
			MeterGroup:         metric.MeterGroup,
			MeterKey:           metric.MeterKey,
			UsageValue:         metric.AggregateValue,
			StartDate:          metric.BeginAt,
			EndDate:            metric.EndAt,
			CreatedBy:          int64(0),
			LastUpdatedBy:      int64(0),
			DateUpdated:        now,
			DateCreated:        now,
		}
		insertUsageParams.GroupBy.Set(metric.GroupBy)
		insertUsageParams.GroupByKeyOrdered = getGroupByKeyOrdered(metric.GroupBy)
		insertUsageParamsArray = append(insertUsageParamsArray, insertUsageParams)
	}
	tx, err := a.pgxConn.Begin(ctx)

	log.Infof("updateUsage: Got transaction")
	if err != nil {
		log.Errorf(" couldn't create transaction: %v", err)
		return err
	}
	defer tx.Rollback(ctx)
	qtx := a.db.WithTx(tx)
	log.Infof("updateUsage: Began transaction")
	err = qtx.DeleteCustomerUsages(ctx,
		dal.DeleteCustomerUsagesParams{CompanyID: companyID, StartDate: beginAt, EndDate: endAt, MeterKey: meterKey})
	log.Infof("updateUsage: DeleteCustomerUsages")
	if err != nil {
		log.Errorf(" couldn't refresh customer usages for companyID: %d,  err: %v", companyID, err)
		return err
	}
	for _, insertUsageParams := range insertUsageParamsArray {
		err := qtx.UpsertCustomerUsages(ctx, insertUsageParams)
		if err != nil {
			log.Errorf(" couldn't insert customer usages: %v,  err: %v", insertUsageParams, err)
			return err
		}
	}

	log.Info("updateUsage: Committing the insert customer usage transaction now..")
	return tx.Commit(ctx)
}

// Because postgres doesn't allow indexing on jsonb fields, and we need the jsonb group_by for select queries for rollup etc,
// we added a column that holds the text of the groupBy in order of the keys, so we can use that in the unique constraint in the
// customer usages table.
func getGroupByKeyOrdered(groupBy map[string]string) sql.NullString {
	rv := sql.NullString{Valid: false}
	keyLength := len(groupBy)
	if keyLength == 0 {
		return rv
	}
	rv.Valid = true
	groupByKeyOrderedText := strings.Builder{}
	keys := make([]string, 0, keyLength)
	for key := range groupBy {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		groupByKeyOrderedText.WriteString(strings.TrimSpace(strings.ToLower(key)))
		groupByKeyOrderedText.WriteString(":")
		groupByKeyOrderedText.WriteString(strings.TrimSpace(strings.ToLower(groupBy[key])))
		groupByKeyOrderedText.WriteString("|")
	}
	rv.String = strings.TrimSuffix(groupByKeyOrderedText.String(), "|")
	return rv
}
