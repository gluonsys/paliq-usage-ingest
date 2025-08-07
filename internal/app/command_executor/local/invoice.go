package local

import (
	"context"
	"github.com/google/uuid"
)

func (ch *CommandsHandler) createCreditInvoice(ctx context.Context, args map[string]string) (uuid.NullUUID, error) {
	return uuid.NullUUID{}, nil
	/*account := ctx.Value(commands.CustomerAccountCtxKey).(*dal.Account)
	creditUID := args[commands.ArgCreditUID]
	paymentPartnerApp := args[commands.ArgPaymentPartnerApp]
	prePaymentTransactionID := args[commands.ArgPrePaymentTransactionID]
	//credit := ch.db.GetCre
	var serviceBillJson entities.BillJsonDBEntity

	bill := dal.SaveCustomerBillParams{
		CompanyID:           account.CompanyID,
		AccountUid:          account.Uid.UUID,
		BillNumber:          billNumber,
		BillingScheduleID:   billingScheduleID,
		StartDate:           startDate,
		EndDate:             endDate,
		BillingCurrencyCode: billingCurrencyCode,
		CustomerName:        customerName,
		Status:              status,
		BillingPriceUnits:   billingPriceUnits,
		CreditsAppliedUnits: sql.NullInt64{Valid: true, Int64: creditsAppliedUnits},
		SubTotalUnits:       subtotalUnits,
		FinalPriceUnits:     finalPriceUnits,
		TaxUnits:            taxUnits,
		TotalDiscountUnits:  sql.NullInt64{Valid: true, Int64: totalDiscountUnits},
		AccountPlanName:     sql.NullString{Valid: true, String: accountPlanName},
		AccountPlanUid:      sql.NullString{Valid: true, String: accountPlanUID},
		PricingPlanUid:      sql.NullString{Valid: true, String: pricingPlanUID},
		CreatedBy:           account.CompanyID,
		LastUpdatedBy:       account.CompanyID,
		BillingEmail:        sql.NullString{Valid: true, String: billingEmail},
		BillingDate:         billingDate,
		DueDate:             dueDate,
		PricingPlanType:     sql.NullString{Valid: true, String: pricingPlanType},
	}

	bill.ServiceBill.Set(serviceBillJson)
	bill.SalesTaxPercent.Set(salesTaxPercent)
	bill.DiscountPercent.Set(discountPercent)
	return ch.db.SaveCustomerBill(ctx, bill)

	*/
}
