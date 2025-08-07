package invoice_workflow

import (
	"context"
	"errors"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"time"
)

func (w *InvoiceWorkflow) getContactMap(ctx context.Context, message *entities.InvoiceWorkflowScheduleSQSMessage) (map[uuid.UUID][]dal.Contact, error) {
	contacts, err := w.db.GetInvoiceContacts(ctx, message.CompanyID)
	if err != nil {
		log.Error("Error with GetInvoiceContacts ....", err)
		return nil, err
	}
	var contactMap = make(map[uuid.UUID][]dal.Contact)

	for _, contact := range contacts {
		cs, ok := contactMap[contact.AccountUid]
		if !ok {
			cs = make([]dal.Contact, 0)
		}
		cs = append(cs, contact)
		contactMap[contact.AccountUid] = cs
	}
	return contactMap, nil
}

func (w *InvoiceWorkflow) getInvoicePdf(bill dal.CustomerBill) ([]byte, error) {
	if bill.BillPdf.Valid {
		return w.S3Client.GetFile(w.billsStoreBucket, bill.BillPdf.String)
	} else {
		return nil, errors.New("PDF does not exist")
	}
}

func (w *InvoiceWorkflow) toAccountInvoiceData(contact dal.Contact, bill dal.CustomerBill) AccountInvoiceData {
	data := AccountInvoiceData{
		Name:         contact.Name,
		BillNumber:   bill.BillNumber,
		CustomerName: bill.CustomerName,
		DueDate:      bill.DueDate,
		BillingDate:  bill.BillingDate,
		StartDate:    bill.StartDate,
		EndDate:      bill.EndDate,
	}

	return data
}

func (w *InvoiceWorkflow) sendEmail(to []dal.Contact, template entities.EmailTemplate, row dal.CustomerBill) error {
	if row.LastEmailSentAt.Valid && row.LastEmailSentAt.Time.Add(time.Hour*24).After(time.Now()) {
		return nil
	}
	pdf, err := w.getInvoicePdf(row)
	if err != nil {
		log.Errorf("error sendEmail getInvoicePdf %v, %v", to, err)
		return err
	}
	data := w.toAccountInvoiceData(to[0], row)
	var toAddress []string
	for _, t := range to {
		toAddress = append(toAddress, t.Email)
	}
	branding := entities.EmailWrapper{
		Content: "",
		Brand:   "",
	}
	err = w.SesClient.SendRawEmail(toAddress, w.emailFrom, template, data, branding, entities.EmailAttachment{
		Name: row.BillNumber + ".pdf",
		Data: pdf,
	})
	if err != nil {
		log.Errorf("error sendEmail %v, %v", to, err)
		return err
	}
	log.Infof("Sent email company %d, invoice %s (%s), %s to %v", row.CompanyID, row.BillNumber, row.Status, template.TemplateName, toAddress)
	return nil
}
