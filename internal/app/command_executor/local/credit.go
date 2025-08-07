package local

import (
	"context"
	"database/sql"
	"errors"
	"github.com/aws/smithy-go/time"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"math/big"
	"paliq-usage/internal/pkg/commands"
	"paliq-usage/internal/pkg/credits"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/paliq_errors"
	"strconv"
	"strings"
)

func (ch *CommandsHandler) addCredit(ctx context.Context, args map[string]string) error {
	params := ch.getInsertCreditParams(args)
	if params == nil {
		return errors.New(paliq_errors.ErrCommandExecutorInvalidArguments)
	}
	ch.db.InsertCredit(ctx, *params)
	return nil
}

func (ch *CommandsHandler) getInsertCreditParams(args map[string]string) *dal.InsertCreditParams {
	creditRestrictionObject := uuid.NullUUID{Valid: false}
	companyID, err := strconv.ParseInt(args[commands.ArgCompanyID], 10, 64)
	if err != nil {
		log.Errorf(" companyID invalid %v", err)
		return nil
	}
	customerID, err := uuid.Parse(args[commands.ArgCustomerUUID])
	if err != nil {
		log.Errorf(" customer UUID invalid %v", err)
		return nil
	}
	creditType, err := strconv.ParseInt(args[commands.ArgCreditType], 10, 32)
	if err != nil {
		log.Errorf(" creditType invalid %v", err)
		return nil
	}

	if args[commands.ArgCreditType] == credits.CreditTypePrePaidPerPlan {
		planID := args[commands.ArgCustomerPlanID]
		if strings.TrimSpace(planID) == "" {
			log.Error(" creditType CreditTypePrePaidPerPlan but no plan id specified.")
			return nil
		}
		planUUID, err := uuid.Parse(planID)
		if err != nil {
			log.Errorf(" plan UUID invalid %v", err)
			return nil
		}
		creditRestrictionObject.Valid = true
		creditRestrictionObject.UUID = planUUID
	}
	amount, err := strconv.ParseFloat(args[commands.ArgAmount], 64)
	if err != nil {
		log.Errorf(" amount invalid %v", err)
		return nil
	}
	amountBigFloat := big.NewFloat(amount)
	amountBigFloat = amountBigFloat.Mul(amountBigFloat, big.NewFloat(100.00))
	amountFloatCents, _ := amountBigFloat.Float64()
	startDate, err := time.ParseDateTime(args[commands.ArgStartDate])
	if err != nil {
		log.Errorf(" start date invalid %v", err)
		return nil
	}
	endDateString := args[commands.ArgEndDate]
	endDate := sql.NullTime{Valid: false}
	if strings.TrimSpace(endDateString) != "" {
		endDateVal, err := time.ParseDateTime(endDateString)
		if err != nil {
			log.Errorf(" end date invalid %v", err)
			return nil
		}
		endDate.Valid = true
		endDate.Time = endDateVal
	}
	insertParams := &dal.InsertCreditParams{
		CompanyID:               companyID,
		CreditAmount:            amountFloatCents, // Convert dollars into cents
		CreditBought:            amountFloatCents,
		CreditTypeID:            sql.NullInt32{Valid: true, Int32: int32(creditType)},
		CreditName:              args[commands.ArgCreditName],
		CreditRestrictionObject: creditRestrictionObject,
		AccountUid:              customerID,
		CreatedBy:               int64(1),
		LastUpdatedBy:           int64(1),
		StartDate:               startDate,
		EndDate:                 endDate,
		Restriction:             true,
	}
	return insertParams
}
