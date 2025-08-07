package billing_api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/aws/aws-sdk-go/service/lambda"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/billing"
	"paliq-usage/internal/pkg/commands"
	"paliq-usage/internal/pkg/credits"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/paliq_errors"
	"paliq-usage/internal/pkg/utils"
	"strconv"
	"strings"
	"time"
)

func (bh *BillingHandler) setBillingSchedule(writer http.ResponseWriter, request *http.Request) {
	log.Infof("setBillingSchedule called.. %v", request.Context())
	_, companyID, err := utils.GetUserIDCompanyIDFromRequest(*request)
	if err != nil {
		log.Errorf(" getBillingSchedule: couldnt get companyID from session..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	customerIDParamValue := chi.URLParam(request, customerIdParam)
	if strings.TrimSpace(customerIDParamValue) == "" {
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	customerID, err := uuid.Parse(customerIDParamValue)
	if err != nil {
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	planIDParamValue := chi.URLParam(request, planIDParam)
	if strings.TrimSpace(planIDParamValue) == "" {
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	planID, err := uuid.Parse(planIDParamValue)
	if err != nil {
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	billingScheduleRequest := entities.SetBillingScheduleRequest{}
	d := json.NewDecoder(request.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(&billingScheduleRequest); err != nil {
		log.Errorf("Incorrect billing Schedule requst json format for payment info company:%d , customer:%s, plan:%s. Ignoring request body %v", companyID, customerIDParamValue, planIDParamValue, err)
	} else {
		log.Infof("Billing Schedule requst json format for payment info company:%d , customer:%s, plan:%s. Ignoring request body %v", companyID, customerIDParamValue, planIDParamValue, billingScheduleRequest)
	}
	planData, err := bh.db.GetCustomerActivePricingPlan(request.Context(),
		dal.GetCustomerActivePricingPlanParams{
			CompanyID: companyID,
			Uid:       uuid.NullUUID{UUID: customerID, Valid: true},
			Uid_2:     uuid.NullUUID{UUID: planID, Valid: true},
		})
	if err != nil {
		log.Errorf("setBillingSchedule:GetCustomerActivePricingPlan: companyID :%d,  customerID:%s, planID:%s, %v", companyID, customerID.String(), planID.String(), err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	var billingSchedules []dal.SaveCustomerBillingScheduleParams
	if planData.PlanType == billing.PlanTypePrePaidUsage || planData.PlanType == billing.PlanTypePrePaidCredit {
		billingSchedules, err = bh.buildPrepaidBillingOneTimeSchedule(request.Context(), billingScheduleRequest, planID, planData)
		paymentTransactionInfoValid := billingScheduleRequest.PaymentPartnerApp != nil && billingScheduleRequest.PrePaymentTransactionID != nil
		if paymentTransactionInfoValid {
			billingSchedules[0].PaymentTransactionInfo = sql.NullString{
				Valid:  true,
				String: *billingScheduleRequest.PaymentPartnerApp + "|" + *billingScheduleRequest.PrePaymentTransactionID,
			}
		} else {
			billingSchedules[0].PaymentTransactionInfo = sql.NullString{Valid: false}
		}
	} else {
		billingSchedules, err = bh.buildBillingSchedules(request.Context(), planID, planData)
	}

	if err != nil {
		log.Errorf("setBillingSchedule:buildBillingSchedules: companyID :%d,  customerID:%s, planID:%s, %v", companyID, customerID.String(), planID.String(), err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	err = bh.saveBillingSchedules(request.Context(), companyID, planID, billingSchedules)
	if err != nil {
		log.Errorf("setBillingSchedule:saveBillingSchedules: companyID :%d,  customerID:%s, planID:%s, %v", companyID, customerID.String(), planID.String(), err)
		if strings.Contains(err.Error(), "plan_id_sequence_id") {
			writer.WriteHeader(http.StatusBadRequest)
		} else {
			writer.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	for _, billingSchedule := range billingSchedules {
		billingScheduleBytes, _ := json.Marshal(billingSchedule)
		log.Infof(" Schedule: companyID :%d,  customerID:%s, planID:%s  :%v ", companyID, customerID.String(), planID.String(), string(billingScheduleBytes))
	}

	if planData.PlanType == billing.PlanTypePrePaidCredit || planData.PlanType == billing.PlanTypePrePaidUsage {
		command := bh.getAddCreditCommand(planData)
		if command.CommandArgs != nil {
			cmdBody, _ := json.Marshal(command)
			result, err := bh.lambdaClient.Invoke(
				&lambda.InvokeInput{FunctionName: &bh.CommandsExecutorArn,
					Payload: cmdBody})
			if err == nil {
				log.Errorf(" Added credit to ledgr for company:%d, customer:%s, plan:%s,  %d", companyID, customerID, planID, result.StatusCode)
			} else {
				log.Errorf(" could not add credit to ledgr for company:%d, customer:%s, plan:%s,  %v", companyID, customerID, planID, err)
			}
		}
	}

	log.Infof(" created billing schedule with %d entries for companyID :%d,  customerID:%s, planID:%s", len(billingSchedules), companyID, customerID.String(), planID.String())
	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	apiResponse := entities.ApiResponse{}
	apiResponse.Result = billingSchedules
	err = enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode response")
		writer.WriteHeader(http.StatusInternalServerError)
	}
}

func (bh *BillingHandler) buildBillingSchedules(ctx context.Context, accountPlanUid uuid.UUID, planData dal.GetCustomerActivePricingPlanRow) (
	[]dal.SaveCustomerBillingScheduleParams, error) {
	var schedules []dal.SaveCustomerBillingScheduleParams
	billingSequence := int32(1)
	billingDurationMonths := 0
	if planData.BillingDurationMonths.Valid {
		billingDurationMonths = int(planData.BillingDurationMonths.Int32)
	}

	if billingDurationMonths == 0 {
		log.Errorf("setBillingSchedule:billingDurationMonths: companyID :%d,  customerID:%s, planID:%s, billingDurationMonths:%d", planData.CompanyID, planData.AccountUid, accountPlanUid, billingDurationMonths)
		return nil, fmt.Errorf(paliq_errors.ErrBillingScheduleNotBuildable)
	}
	billingStartDate := planData.StartDate.In(utils.DefaultTimeZone)
	billingEndDate := planData.EndDate.In(utils.DefaultTimeZone)
	if billingEndDate.Before(billingEndDate) {
		log.Errorf("setBillingSchedule:billingDurationMonths: end date before start date. companyID :%d,  customerID:%s, planID:%s start: %s , end:%s , billingDurationMonths: %d", planData.CompanyID, planData.AccountUid, accountPlanUid, billingStartDate.String(), billingEndDate.String(), billingDurationMonths)
		return nil, fmt.Errorf(paliq_errors.ErrBillingScheduleNotBuildable)
	}

	currentBillStartDate := billingStartDate
	for {
		currentBillEndDate := currentBillStartDate.AddDate(0, billingDurationMonths, 0)
		log.Infof("currentBillStartDate: %s currentBillEndDate: %s   billingEndDate: %s", currentBillStartDate.String(), currentBillEndDate.String(), billingEndDate.String())
		if currentBillEndDate.After(billingEndDate.AddDate(0, 0, 1)) {
			log.Infof("setBillingSchedule : Please check - billingDurationMonths, start exceeded end date. Not adding this to the schedule. companyID :%d,  customerID:%s, planID:%s start: %s , end:%s , billingDurationMonths: %d", planData.CompanyID, planData.AccountUid, accountPlanUid, billingStartDate.String(), billingEndDate.String(), billingDurationMonths)
			return schedules, nil
		}
		schedule := dal.SaveCustomerBillingScheduleParams{
			Label:            planData.Name,
			BillingStartDate: currentBillStartDate,
			BillingEndDate:   currentBillEndDate,
			CustomerPlanID:   accountPlanUid,
			CustomerID:       planData.AccountUid,
			CompanyID:        planData.CompanyID,
			CreatedBy:        planData.CompanyID,
			LastUpdatedBy:    planData.CompanyID,
			BillingSequence:  billingSequence,
			PlanType:         billing.PlanTypeRegular,
			PricingPlanID:    planData.PlanID,
		}
		billingSequence++
		schedules = append(schedules, schedule)
		if currentBillEndDate.Equal(billingEndDate.AddDate(0, 0, 1)) {
			break
		}
		currentBillStartDate = currentBillEndDate
	}
	return schedules, nil
}

func (bh *BillingHandler) buildPrepaidBillingOneTimeSchedule(ctx context.Context, billingScheduleRequest entities.SetBillingScheduleRequest, accountPlanUid uuid.UUID, planData dal.GetCustomerActivePricingPlanRow) ([]dal.SaveCustomerBillingScheduleParams, error) {
	return []dal.SaveCustomerBillingScheduleParams{
		{
			Label:            planData.Name,
			BillingStartDate: planData.StartDate,
			BillingEndDate:   planData.EndDate,
			CustomerPlanID:   accountPlanUid,
			CustomerID:       planData.AccountUid,
			CompanyID:        planData.CompanyID,
			CreatedBy:        planData.CompanyID,
			LastUpdatedBy:    planData.CompanyID,
			BillingSequence:  1,
			PlanType:         planData.PlanType,
			PricingPlanID:    planData.PlanID,
		},
	}, nil
}

func (bh *BillingHandler) saveBillingSchedules(ctx context.Context, companyID int64, planID uuid.UUID, schedules []dal.SaveCustomerBillingScheduleParams) error {
	tx, err := bh.pgxConn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	qtx := bh.db.WithTx(tx)
	log.Infof("saveBillingSchedules: Began transaction")

	for _, schedule := range schedules {
		err := qtx.SaveCustomerBillingSchedule(ctx, schedule)
		if err != nil {
			log.Errorf(" couldn't insert billing schedule : %v,  err: %v", schedule, err)
			return err
		}
	}
	qtx.UpdateAccountPlanBillingScheduleStatus(ctx,
		dal.UpdateAccountPlanBillingScheduleStatusParams{
			CompanyID: companyID,
			Uid: uuid.NullUUID{
				Valid: true,
				UUID:  planID,
			},
			BillingScheduleStatus: billingScheduleCreated,
		})
	return tx.Commit(ctx)
}

func (bh *BillingHandler) getAddCreditCommand(planData dal.GetCustomerActivePricingPlanRow) entities.Command {
	command := &entities.Command{Target: commands.TargetPaliq, CommandName: commands.AddCredit}
	if !planData.FixedCharge.Valid {
		return *command
	}
	args := make(map[string]string)
	companyID := strconv.FormatInt(planData.CompanyID, 10)
	customerID := planData.AccountUid.String()
	switch planData.PlanType {
	case billing.PlanTypePrePaidUsage:
		args[commands.ArgCreditType] = credits.CreditTypePrePaidPerPlan
	case billing.PlanTypePrePaidCredit:
		args[commands.ArgCreditType] = credits.CreditTypePrePaidPerAccount
	default:
		return *command
	}
	args[commands.ArgCompanyID] = companyID
	args[commands.ArgCustomerUUID] = customerID
	args[commands.ArgCustomerPlanID] = planData.AccountPlanUid.UUID.String()
	args[commands.ArgCurrencyCode] = "USD"
	args[commands.ArgAmount] = strconv.FormatFloat(planData.FixedCharge.Float64, 'f', 2, 64)
	args[commands.ArgStartDate] = planData.StartDate.Format(time.RFC3339)
	if !planData.CreditRollover.Valid || !planData.CreditRollover.Bool {
		args[commands.ArgEndDate] = planData.EndDate.Format(time.RFC3339)
	}
	args[commands.ArgCreditName] = planData.Name
	command.CommandArgs = args
	return *command
}
