package stripe

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/iancoleman/strcase"
	log "github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v74"
	"paliq-usage/internal/pkg/commands"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"reflect"
	"strings"
)

func (ch *CommandsHandler) createCustomer(ctx context.Context, args map[string]string) error {
	account := ctx.Value(commands.CustomerAccountCtxKey).(*dal.Account)
	// Assume activeMappings is of size 1
	activeMappings, err := ch.db.GetActiveIntegrationsByCompanyAndPartner(ctx,
		dal.GetActiveIntegrationsByCompanyAndPartnerParams{
			CompanyID: account.CompanyID,
			AppName:   dal.PartnerAppStripe,
		},
	)

	if err != nil {
		log.Errorf(" could not load stripe active integration mappings for company  %d", account.CompanyID)
		return err
	}
	if len(activeMappings) != 1 {
		return errors.New(fmt.Sprintf("expected one stripe active integration.. found %d", len(activeMappings)))
	}

	customerParams, err := ch.mapAccountToStripe(ctx, *account, activeMappings[0])
	if err != nil {
		return err
	}
	return ch.callStripeCreateCustomer(ctx, account.CompanyID, account.Uid.UUID, customerParams)
}

func (ch *CommandsHandler) mapAccountToStripe(ctx context.Context, account dal.Account, integrationMapping dal.GetActiveIntegrationsByCompanyAndPartnerRow) (*stripe.CustomerParams, error) {
	var mapping entities.FieldMapping
	if err := json.Unmarshal(integrationMapping.Mapping.Bytes, &mapping); err != nil {
		log.Errorf(" couldn't read mapping json for companyID:%d, Integration:%v", account.CompanyID, dal.PartnerAppStripe)
		return nil, err
	}
	var customerParams stripe.CustomerParams
	customerMetadata := map[string]string{}
	customerParams.Context = ctx
	customerParams.StripeAccount = &integrationMapping.AppAccountID
	customerParams.Name = &account.Name
	customerParams.Phone = &account.Phone.String
	idempotencyKey := account.Uid.UUID.String()
	customerParams.IdempotencyKey = &idempotencyKey
	var addressParams stripe.AddressParams
	addressParams.Country = &account.Country.String
	addressParams.City = &account.City.String
	addressParams.State = &account.State.String
	addressParams.Line1 = &account.AddressLine1.String
	addressParams.Line2 = &account.AddressLine2.String
	addressParams.PostalCode = &account.Zip.String
	customerParams.Address = &addressParams
	for pField, sField := range mapping.Account {
		if strings.HasPrefix(sField, "metadata.") {
			log.Infof(" mapping %s to %s", pField, sField)
			sVal, err := mapPaliqAccountToStripCustomerField(pField, reflect.ValueOf(account))
			if err != nil {
				return nil, err
			}
			customerMetadata[strings.Split(sField, ".")[1]] = sVal
		}
	}
	customerParams.Metadata = customerMetadata
	log.Infof(" CustomerParams:---> %v", customerParams)
	return &customerParams, nil
}

func (ch *CommandsHandler) callStripeCreateCustomer(ctx context.Context, companyID int64, customerUUID uuid.UUID, customerParams *stripe.CustomerParams) error {
	customer, err := ch.stripeClient.Customers.New(customerParams)
	if err == nil {
		log.Infof(" created customer for company %d, Name: %s ", companyID, customer.Name)
		ch.db.UpsertIntegrationPartnerIds(ctx,
			dal.UpsertIntegrationPartnerIdsParams{
				CompanyID:         companyID,
				AccountUid:        customerUUID,
				AppName:           dal.PartnerAppStripe,
				SourceAccountUuid: customer.ID,
			})
	}

	return err
}

func mapPaliqAccountToStripCustomerField(pField string, rC reflect.Value) (string, error) {
	rCNode := rC
	rCNode = rCNode.FieldByName(strcase.ToCamel(pField))
	if rCNode.Kind() == reflect.Ptr {
		rCNode = reflect.Indirect(rCNode)
	} else if rCNode.Kind() == reflect.Map { // Only allowed map[string]string and thus can not be of length > 2
		lFieldAccessPath := len(pField)
		if lFieldAccessPath > 2 {
			return "", errors.New(" map type in imported object type can only have string as value.")
		}
		rCNode = rCNode.MapIndex(reflect.ValueOf(pField[lFieldAccessPath-1]))
	}
	return rCNode.String(), nil
}
