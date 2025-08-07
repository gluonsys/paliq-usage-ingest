package billing

import (
	"encoding/json"
	"github.com/Rhymond/go-money"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"strings"
)

func ConvertToBillResponse(bill dal.GetCustomerBillRow, company dal.Company, billID string) (entities.BillDetailRestResponseEntity, error) {
	billResponse := entities.BillDetailRestResponseEntity{}
	billResponse.BillingDate = &bill.BillingDate
	billResponse.Status = &bill.Status
	billResponse.DueDate = bill.DueDate
	billResponse.UID = &billID
	var billDetail entities.BillJsonDBEntity
	billResponse.CurrencyCode = bill.BillingCurrencyCode
	billResponse.CurrencySymbol = money.GetCurrency(strings.ToUpper(billResponse.CurrencyCode)).Grapheme
	if err := json.Unmarshal(bill.ServiceBill.Bytes, &billDetail); err != nil {
		log.Errorf(" getBillDetail: couldnt parse bill detail json for Id %s , got %v", billID, err)
		return billResponse, err
	}
	billResponse.BillNumber = &bill.BillNumber
	billResponse.StartAt = bill.StartDate
	billResponse.EndAt = bill.EndDate

	billResponse.CustomerName = bill.Name
	billResponse.ExternalCustomerID = bill.ExternalGuid.String
	billResponse.BillingEmail = bill.InvoiceEmail.String
	billResponse.CurrencyCode = bill.BillingCurrencyCode
	log.Infof("billResponse.CurrencyCode: %s", bill.BillingCurrencyCode)
	billResponse.CurrencySymbol = money.GetCurrency(strings.ToUpper(bill.BillingCurrencyCode)).Grapheme
	billResponse.Tax = utils.CentsToDollar(bill.TaxUnits)
	billResponse.Discount = utils.CentsToDollar(bill.TotalDiscountUnits.Int64)
	billResponse.Charges = utils.CentsToDollar(bill.BillingPriceUnits)
	billResponse.Credits = utils.CentsToDollar(bill.CreditsAppliedUnits.Int64)
	billResponse.SubTotal = utils.CentsToDollar(bill.BillingPriceUnits - bill.TotalDiscountUnits.Int64 - bill.CreditsAppliedUnits.Int64)
	billResponse.Total = utils.CentsToDollar(bill.BillingPriceUnits - bill.TotalDiscountUnits.Int64 - bill.CreditsAppliedUnits.Int64 + bill.TaxUnits)
	if billResponse.Total == 0 { // TODO Fix this - for prepaid plans.
		billResponse.Total = utils.CentsToDollar(bill.FinalPriceUnits)
	}
	var salesTaxPercentage, discountPercentage float64
	bill.SalesTaxPercent.AssignTo(&salesTaxPercentage)
	bill.DiscountPercent.AssignTo(&discountPercentage)
	billResponse.SalesTaxPercent = salesTaxPercentage
	billResponse.DiscountPercent = discountPercentage
	billResponse.BilledServices = BuildServiceBillRestEntities(billDetail.BilledServices)
	billResponse.AppliedCredits = buildAppliedCreditRestEntities(billDetail.Credits)
	billResponse.CompanyName = company.Name
	billResponse.CompanyAddress = entities.Address{
		Line1:   company.AddressLine1.String,
		Line2:   company.AddressLine2.String,
		City:    company.City.String,
		Zip:     company.Zip.String,
		State:   company.State.String,
		Country: "USA",
	}
	billResponse.CustomerAddress = entities.Address{
		Line1:   bill.AddressLine1.String,
		Line2:   bill.AddressLine2.String,
		City:    bill.City.String,
		Zip:     bill.Zip.String,
		State:   bill.State.String,
		Country: "USA",
	}
	return billResponse, nil
}

func BuildServiceBillRestEntities(in []*entities.ServiceBillDBEntity) []*entities.ServiceBillRestResponseEntity {
	var rv []*entities.ServiceBillRestResponseEntity
	for _, dbEntity := range in {
		restEntity := entities.ServiceBillRestResponseEntity{}
		restEntity.ServiceUID = dbEntity.ServiceUID
		restEntity.ServiceName = dbEntity.ServiceName
		restEntity.Discount = utils.CentsToDollar(dbEntity.Discount)
		restEntity.Charges = utils.CentsToDollar(dbEntity.Charges)
		var restBilledMeters []*entities.MeterBillRestResponseEntity
		for i, dbMeter := range dbEntity.BilledMeters {
			log.Infof("dbMeter: %d, value:%d", i, dbMeter)
			restMeter := entities.MeterBillRestResponseEntity{}
			restMeter.MeterName = dbMeter.MeterName
			restMeter.MeterUsage = dbMeter.MeterUsage
			restMeter.Discount = utils.CentsToDollar(dbMeter.Discount)
			restMeter.Charges = utils.CentsToDollar(dbMeter.Charges)
			restBilledMeters = append(restBilledMeters, &restMeter)
		}
		restEntity.BilledMeters = restBilledMeters
		rv = append(rv, &restEntity)
	}
	return rv
}

func buildAppliedCreditRestEntities(in []entities.CreditAppliedDBEntity) []entities.CreditAppliedRestResponseEntity {
	var rv []entities.CreditAppliedRestResponseEntity
	for _, dbEntity := range in {
		restCredit := entities.CreditAppliedRestResponseEntity{}
		restCredit.CreditId = dbEntity.CreditId
		restCredit.CreditName = dbEntity.CreditName
		restCredit.Amount = utils.CentsToDollar(dbEntity.Amount)
		rv = append(rv, restCredit)
	}
	return rv
}
