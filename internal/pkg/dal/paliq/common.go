package paliq

import (
	"context"
	"database/sql"
	"paliq-usage/internal/pkg/dal"
)

func GetServiceIDToServiceDetailMap(ctx context.Context, db *dal.Queries, companyID int64) (map[string]dal.Service, error) {
	services, err := db.GetAllServicesByCompany(ctx, sql.NullInt64{Int64: companyID, Valid: true})
	if err != nil {
		return nil, err
	}
	rv := make(map[string]dal.Service)
	for _, service := range services {
		rv[service.Uid.UUID.String()] = service
	}
	return rv, nil
}

func GetMeterKeyToMeterDetailMap(ctx context.Context, db *dal.Queries, companyID int64) (map[string]dal.GetAllServiceMetersByCompanyRow, error) {
	serviceMeters, err := db.GetAllServiceMetersByCompany(ctx, companyID)
	if err != nil {
		return nil, err
	}
	rv := make(map[string]dal.GetAllServiceMetersByCompanyRow)
	for _, serviceMeter := range serviceMeters {
		rv[serviceMeter.MeterKey.String] = serviceMeter
	}
	return rv, nil
}
