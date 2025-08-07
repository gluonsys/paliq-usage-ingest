package tsdb

const (
	queryInsertMetrics = `
		INSERT INTO usages (time, event_id, company_id, external_customer_id, meter_group, meter_key, attributes) 
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT ("time","event_id", "company_id","external_customer_id" ) DO
		UPDATE SET meter_group=$5,meter_key=$6, attributes=$7;
`
	queryGetMetricsSelectClause = `
	SELECT time_bucket('15 minutes', time) as bucket, external_customer_id %s %s 
	FROM usages WHERE company_id = $3 and meter_group = $4 %s and 
	time >= $1 and time < $2  
	GROUP BY bucket, external_customer_id %s`

	queryRdsInsertMetrics = `
		INSERT INTO usages (time, event_id, company_id, external_customer_id, meter_group, meter_key, attributes, bucket) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, date_bin('15 minutes', $1, TIMESTAMP '2001-01-01'))
		ON CONFLICT ("time","event_id", "company_id", "meter_group","external_customer_id" ) DO
		UPDATE SET meter_key=$6, attributes=$7;
`

	queryRdsGetMetricsSelectClause = `
	SELECT bucket, external_customer_id %s %s 
	FROM usages WHERE company_id = $3 and meter_group = $4 %s and 
	bucket >= $1 and bucket < $2  
	GROUP BY bucket, external_customer_id %s`

	queryGetMetricsFilterByMeterKeyClause = ` and meter_key = $5 `
)
