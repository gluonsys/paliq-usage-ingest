package usage_bill_creator

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/billing"
	"paliq-usage/internal/pkg/dal"
)

func (bc *BillCreator) createBillPdf(ctx context.Context, companyID int64, planID uuid.UUID, billUID uuid.NullUUID, billingScheduleUid string) {
	customerBillDB, err := bc.db.GetCustomerBill(ctx,
		dal.GetCustomerBillParams{
			CompanyID: companyID,
			Uid:       billUID,
		})
	if err != nil {
		log.Errorf("createBillPdf: GetCustomerBill couldnt retrieve the bill for company: %d, billUID:%v \n %v", companyID, billUID, err)
		return
	}

	companyDB, err := bc.db.GetCompany(ctx, companyID)

	if err != nil {
		log.Errorf("createBillPdf: GetCompany couldnt retrieve the company: %d, billUID:%v \n %v", companyID, billUID, err)
		return
	}

	billDetailRestResponseEntity, err := billing.ConvertToBillResponse(customerBillDB, companyDB, billUID.UUID.String())
	if err != nil {
		log.Errorf("createBillPdf: ConvertToBillResponse couldnt convert the bill for company: %d, billUID:%v \n %v", companyID, billUID, err)
		return
	}
	pdfURL, pdfBytes, err := GenerateBillPDFBytes(companyID, planID.String(), billDetailRestResponseEntity)
	if err != nil {
		log.Errorf("createBillPdf: GenerateBillPDFBytes couldnt generate the pdf bytes for the bill for company: %d, billUID:%v \n %v", companyID, billUID, err)
		return
	}

	err = bc.S3Client.SaveFile(bc.billsStoreBucket, pdfURL, pdfBytes)
	if err != nil {
		log.Errorf("createBillPdf: SaveFile couldnt save the pdf for the bill for company: %d, billUID:%v \n %v", companyID, billUID, err)
		return
	}
	bc.db.UpdateCustomerBillPDFUrl(ctx,
		dal.UpdateCustomerBillPDFUrlParams{
			Uid:     billUID,
			BillPdf: sql.NullString{Valid: true, String: pdfURL},
		},
	)
}
