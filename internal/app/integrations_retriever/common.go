package integrations_retriever

import (
	"context"
	"errors"
	"github.com/iancoleman/strcase"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/utils"
	"reflect"
	"strings"
	"time"
)

func (r *Retriever) saveToIntegrationAccountsStaging(ctx context.Context, entity string, companyId int64, stagingAccounts []dal.UpsertIntegrationPartnerStagingCustomersParams, requestedAt time.Time) error {
	batch := &pgx.Batch{}
	rowsAffected := int64(0)

	log.Infof("saveToIntegrationCustomerAccountsStaging: Began batch creation..")
	for _, row := range stagingAccounts {
		if entity == utils.SyncEntityAccountId {
			batch.Queue(dal.UpsertIntegrationPartnerStagingIds, companyId, row.ExternalGuid, row.AppName, row.PartnerCustomerID,
				requestedAt, requestedAt,
			)
		} else {
			batch.Queue(dal.UpsertIntegrationPartnerStagingCustomers, row.Name, row.ExternalGuid, row.Url, row.Phone, row.AddressLine1,
				row.AddressLine2, row.AddressLine3, row.Country, row.City, row.State, row.Zip,
				row.InvoiceEmail, row.OverageAlertEmail, row.BillingAlertEmail, companyId, row.PartnerCustomerID, row.AppName,
				requestedAt, requestedAt,
			)
		}
	}
	br := r.pgxConn.SendBatch(ctx, batch)
	defer br.Close()
	cTag, err := br.Exec()
	rowsAffected += cTag.RowsAffected()
	if err != nil {
		log.Errorf("Unable to execute statements in batch queue %v\n", err)
		return err
	}

	log.Info("updateUsage: Committing the insert customer usage transaction now..")
	return nil
}

func (r *Retriever) integrationAccountMappingFunc(appName dal.PartnerApp, mapping map[string]string) (func(interface{}) (dal.UpsertIntegrationPartnerStagingCustomersParams, error), error) {
	mFunc := func(pC interface{}) (dal.UpsertIntegrationPartnerStagingCustomersParams, error) {
		pA := dal.UpsertIntegrationPartnerStagingCustomersParams{AppName: appName}
		rC := reflect.ValueOf(pC)
		rP := reflect.ValueOf(&pA)
		for pField, sField := range mapping {
			err := mapCustomerAccountField(pField, sField, rC, rP)
			if err != nil {
				return pA, err
			}
		}
		return pA, nil
	}

	return mFunc, nil
}

func mapCustomerAccountField(pField, sField string, rC, rP reflect.Value) error {
	rPObject := rP.Elem()
	pFieldName := strcase.ToCamel(pField)
	sFieldAccessPath := strings.Split(sField, ".")
	rCNode := rC
	for _, sFieldPathNode := range sFieldAccessPath {
		rCNode = rCNode.FieldByName(strcase.ToCamel(sFieldPathNode))
		if rCNode.Kind() == reflect.Ptr {
			rCNode = reflect.Indirect(rCNode)
		} else if rCNode.Kind() == reflect.Map { // Only allowed map[string]string and thus can not be of length > 2
			lFieldAccessPath := len(sFieldAccessPath)
			if lFieldAccessPath > 2 {
				return errors.New(" map type in imported object type can only have string as value.")
			}
			rCNode = rCNode.MapIndex(reflect.ValueOf(sFieldAccessPath[lFieldAccessPath-1]))
			break
		}
	}
	pFieldV := rPObject.FieldByName(pFieldName)
	switch pFieldV.Kind() {
	case reflect.String:
		rPObject.FieldByName(pFieldName).SetString(rCNode.String())
	case reflect.Struct: // Only Nullable String types supported
		if !strings.Contains(rCNode.String(), invalidValue) {
			rPObject.FieldByName(pFieldName).FieldByName("String").SetString(rCNode.String())
			rPObject.FieldByName(pFieldName).FieldByName("Valid").SetBool(true)
		} else {
			rPObject.FieldByName(pFieldName).FieldByName("Valid").SetBool(false)
		}
	default:
		log.Errorf("mapCustomerAccountField: kind not handled, %s of type  %v", pFieldName, pFieldV.Kind())
	}
	return nil
}

func (r *Retriever) saveToIntegrationChargesStaging(ctx context.Context, companyId int64, stagingCharges []dal.UpsertIntegrationStagingChargesParams) error {
	batch := &pgx.Batch{}
	rowsAffected := int64(0)

	log.Infof("saveToIntegrationChargesStaging: Began batch creation..")
	for _, row := range stagingCharges {
		batch.Queue(dal.UpsertIntegrationStagingCharges, row.AppName, companyId,
			row.TransactionID, row.TransactionDate,
			row.Amount, row.AmountCaptured, row.AmountRefunded, row.Currency,
			row.InvoiceID, row.CustomerID, row.DateCreated,
		)
	}
	br := r.pgxConn.SendBatch(ctx, batch)
	defer br.Close()
	cTag, err := br.Exec()
	rowsAffected += cTag.RowsAffected()
	if err != nil {
		log.Errorf("Unable to execute statements in batch queue %v\n", err)
		return err
	}

	log.Info("updateUsage: Committing the insert charges usage transaction now..")
	return nil
}
