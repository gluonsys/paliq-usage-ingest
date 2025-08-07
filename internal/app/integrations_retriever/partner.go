package integrations_retriever

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/iancoleman/strcase"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"reflect"
	"strings"
	"time"
)

func (r *Retriever) saveToPartnerCustomersStaging(ctx context.Context, stagingCustomers []dal.UpsertIntegrationPartnerStagingCustomersParams, requestedAt time.Time) error {
	batch := &pgx.Batch{}
	rowsAffected := int64(0)

	log.Infof("saveToPartnerCustomersStaging: Began batch creation..")
	for _, stagingCustomer := range stagingCustomers {
		batch.Queue(dal.UpsertIntegrationPartnerStagingCustomers, stagingCustomer.Name, stagingCustomer.ExternalGuid, stagingCustomer.Url, stagingCustomer.Phone, stagingCustomer.AddressLine1,
			stagingCustomer.AddressLine2, stagingCustomer.AddressLine3, stagingCustomer.Country, stagingCustomer.City, stagingCustomer.State, stagingCustomer.Zip,
			stagingCustomer.InvoiceEmail, stagingCustomer.OverageAlertEmail, stagingCustomer.BillingAlertEmail, stagingCustomer.CompanyID, stagingCustomer.PartnerCustomerID, stagingCustomer.AppName,
			requestedAt, requestedAt,
		)
	}
	br := r.pgxConn.SendBatch(ctx, batch)
	defer br.Close()
	for _, row := range stagingCustomers {
		cTag, err := br.Exec()
		rowsAffected += cTag.RowsAffected()
		if err != nil {
			log.Errorf("Unable to execute statements in batch queue %v , row errored out first is %v\n", row, err)
			return err
		}
	}

	log.Info("updateUsage: Committing the insert customer usage transaction now..")
	return nil
}

func (r *Retriever) partnerCustomerMappingFunc(message entities.IntegrationScheduleSQSMessage) (func(interface{}) (dal.UpsertIntegrationPartnerStagingCustomersParams, error), error) {
	var fieldMapping entities.FieldMapping
	if err := json.Unmarshal(message.Mapping.Bytes, &fieldMapping); err != nil {
		log.Errorf(" couldn't read mapping json for companyID:%d, IntegrationID:%v", message.CompanyID, message.IntegrationID)
		return nil, err
	}
	mFunc := func(pC interface{}) (dal.UpsertIntegrationPartnerStagingCustomersParams, error) {
		mapping := fieldMapping.Account
		pA := dal.UpsertIntegrationPartnerStagingCustomersParams{}
		rC := reflect.ValueOf(pC)
		rP := reflect.ValueOf(&pA)
		for pField, sField := range mapping {
			err := mapCustomerField(pField, sField, rC, rP)
			if err != nil {
				return pA, err
			}
		}
		return pA, nil
	}

	return mFunc, nil
}

func mapCustomerField(pField, sField string, rC, rP reflect.Value) error {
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
		log.Errorf("mapCustomerField: kind not handled, %s of type  %v", pFieldName, pFieldV.Kind())
	}
	return nil
}
