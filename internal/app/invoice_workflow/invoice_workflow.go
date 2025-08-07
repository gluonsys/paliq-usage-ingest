package invoice_workflow

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/aws/aws-lambda-go/events"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v74/client"
	"paliq-usage/configs"
	"paliq-usage/internal/app/invoice_workflow/templates"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"paliq-usage/internal/pkg/paliq_errors"
	"paliq-usage/internal/pkg/s3_lib"
	"paliq-usage/internal/pkg/ses_lib"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

const (
	integrations = "integrations"
)

type InvoiceWorkflow struct {
	db               *dal.Queries
	pgxConn          *pgx.Conn
	jcClient         *job_control.JobControlClient
	S3Client         *s3_lib.S3Client
	SesClient        *ses_lib.SesClient
	StripeClient     *client.API
	ConnectedApps    *[]dal.CompanyConnectedApp
	emailFrom        string
	billsStoreBucket string
	appRegion        string
	appEnv           string
}

type AccountInvoiceData struct {
	Name string

	BillNumber   string
	BillPdfUrl   string
	CustomerName sql.NullString
	DueDate      time.Time
	BillingDate  time.Time
	StartDate    time.Time
	EndDate      time.Time
}

func NewInvoiceWorkflow(ctx context.Context, cfg *configs.Config) (*InvoiceWorkflow, error) {
	w := &InvoiceWorkflow{}
	jcClient, err := job_control.NewJobControlClient(cfg.JobControlTable, cfg.Region)
	if err != nil {
		log.Error("Could not initialize the TypedJob Control client..", err)
		return nil, err
	}
	w.jcClient = jcClient

	dbPassword, err := utils.GetParameterWithDecryption(cfg.DbPasswordStore)
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, dbPassword, strings.Split(cfg.DbUrl, ":")[0], cfg.DbPort, cfg.DbName)
	pgxConn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		log.Error("Could not initialize InvoiceWorkflow: : Failed connecting to Postgres App DB", err)
		return nil, err
	}
	pgxConn.Config().LogLevel = pgx.LogLevelDebug
	w.pgxConn = pgxConn
	queries := dal.New(pgxConn)
	w.db = queries

	s3Client, err := s3_lib.NewS3Client(cfg.Region)
	if err != nil {
		log.Error("Could not initialize the S3 client..", err)
		return nil, err
	}
	w.S3Client = s3Client
	w.billsStoreBucket = cfg.BillsStoreBucket

	sesClient, err := ses_lib.NewSesClient(cfg.Region)
	if err != nil {
		log.Error("Could not initialize the SES client..", err)
		return nil, err
	}
	w.SesClient = sesClient

	w.appEnv = cfg.Environment
	w.appRegion = cfg.Region
	w.emailFrom = cfg.InvoiceEmailFrom
	return w, nil
}

func (w *InvoiceWorkflow) ConsumeSQSEvent(events *events.SQSEvent) error {
	ctx := context.Background()
	log.Info("Event: ", events)
	totalBills := len(events.Records)
	if totalBills > 1 {
		log.Error(" mis-configured consumer. The batch size should be 1")
		return errors.New(paliq_errors.ErrMisConfiguredSQSBatchSize)
	}
	record := events.Records[0]
	message := &entities.InvoiceWorkflowScheduleSQSMessage{}
	err := json.Unmarshal([]byte(record.Body), message)
	if err != nil {
		log.Errorf("invalid json in message: %v,  %v", record.Body, err)
		return nil
	}
	var ownerID string
	if !w.canProceed(*message, &ownerID) {
		log.Infof("bill already submitted..%v", *message)
		return nil
	}
	defer w.release(ownerID, *message)

	w.getConnectedApps(ctx, message.CompanyID, message.CompanyUID)
	w.processInvoice(ctx, message)
	log.Info("Done with one sqs record for processing invoices..")
	return nil
}

func (w *InvoiceWorkflow) getConnectedApps(ctx context.Context, companyId int64, companyUid uuid.UUID) {
	apps, err := w.db.GetConnectedInvoiceApps(ctx, companyId)
	if err != nil {
		log.Errorf("error getting ConnectedApps for companyId %d, %v", companyId, err)
		return
	}
	w.ConnectedApps = &apps

	for _, app := range apps {
		if app.AppName == dal.PartnerAppStripe {
			w.addStripeClient(companyUid)
		}
	}
}

func (w *InvoiceWorkflow) processInvoice(ctx context.Context, message *entities.InvoiceWorkflowScheduleSQSMessage) {
	autoApproveDays := message.InvoiceAutoApproveDays
	sendDueEmail := message.InvoiceSendDueEmail
	sendDueBeforeDays := message.InvoiceSendDueEmailDays
	sendOverdueEveryDays := message.InvoiceSendOverdueEmailDays

	bills, err := w.db.GetInvoices(ctx, message.CompanyID)
	if err != nil {
		log.Error("Error with GetInvoices ....", err)
		return
	}

	var contactMap = make(map[uuid.UUID][]dal.Contact)

	if sendDueEmail || sendDueBeforeDays > 0 || sendOverdueEveryDays > 0 {
		contactMap, err = w.getContactMap(ctx, message)
		if err != nil {
			log.Error("Error with GetInvoiceContacts ....", err)
			return
		}
	}

	// workflow_states: init, kickoff, due, overdue, paid, done
	var newBills []dal.CustomerBill
	now := time.Now()
	for _, bill := range bills {
		next := bill.Status
		curr := bill.Status
		if bill.Status == "new" && autoApproveDays < 0 {
			newBills = append(newBills, bill)
		}
		to, sendEmails := contactMap[bill.AccountUid]

		switch bill.Status {
		case "new":
			if autoApproveDays < 0 {
				continue
			} else if autoApproveDays == 0 {
				next = "approved"
			} else if bill.DateCreated.AddDate(0, 0, int(autoApproveDays)).Before(now) {
				next = "approved"
			} else {
				continue
			}
			fallthrough
		case "approved":
			if sendEmails && sendDueEmail && w.sendEmail(to, templates.AccountNewInvoice, bill) != nil {
				continue
			}
			if w.sendExternalInvoice(ctx, &bill) != nil {
				continue
			}
			next = "due"
		case "due":
			if bill.DueDate.Before(now) {
				// due date is in the past
				if sendEmails && sendOverdueEveryDays > 0 && w.sendEmail(to, templates.AccountOverdueInvoice, bill) != nil {
					continue
				}
				next = "overdue"
			} else if sendDueBeforeDays > 0 && bill.DueDate.AddDate(0, 0, int(-sendDueBeforeDays)).Before(now) {
				// due date is within N days
				if sendEmails && w.sendEmail(to, templates.AccountDueInvoice, bill) != nil {
					continue
				}
			} else {
				continue
			}
		case "overdue":
			if sendOverdueEveryDays > 0 && bill.LastEmailSentAt.Time.AddDate(0, 0, int(sendOverdueEveryDays)).After(now) {
				// it has been a while since last email was sent
				if sendEmails && w.sendEmail(to, templates.AccountOverdueInvoice, bill) != nil {
					continue
				}
			} else {
				continue
			}
		case "paid":
			if sendEmails && w.sendEmail(to, templates.AccountPaidInvoice, bill) != nil {
				continue
			}
			next = "Paid"
		default:
			log.Errorf("Unexpected WorkflowStatus %s", bill.Status)
		}

		// avoid race conditions: payment could happen anytime. So, update only if the state has not changed for any other reason
		err := w.updateWorkflowStatus(ctx, bill.CompanyID, bill.Uid, now, curr, next)
		if err != nil {
			log.Errorf("error updateSubmitStatus bill uid=%v, %v", bill.Uid, err)
		}
	}

	if newBills != nil {
		//		w.sendEmail(ctx, message.InvoiceEmailName, message.InvoiceEmailAddress, "company_daily_report", initBills)
	}
}

func (w *InvoiceWorkflow) sendExternalInvoice(ctx context.Context, bill *dal.CustomerBill) error {
	// TODO change logic to post to more than one external provider
	for _, app := range *w.ConnectedApps {
		if app.AppName == dal.PartnerAppStripe {
			return w.sendInvoiceToStripe(ctx, bill)
		}
	}
	return nil
}

func (w *InvoiceWorkflow) updateExternalInvoiceStatus(ctx context.Context, companyId int64, billUid uuid.NullUUID, externalInvoiceApp dal.PartnerApp, externalInvoiceId string, status string) error {
	err := w.db.UpdateCustomerBillExtInvoice(ctx, dal.UpdateCustomerBillExtInvoiceParams{
		CompanyID: companyId,
		Uid:       billUid,
		Status:    status,
		ExternalInvoiceApp: dal.NullPartnerApp{
			PartnerApp: externalInvoiceApp,
			Valid:      true,
		},
		ExternalInvoiceID: sql.NullString{String: externalInvoiceId, Valid: externalInvoiceId != ""},
	})
	return err
}

func (w *InvoiceWorkflow) updateWorkflowStatus(ctx context.Context, companyId int64, billUid uuid.NullUUID, now time.Time, currStatus, nextStatus string) error {
	err := w.db.UpdateCustomerBillWorkflow(ctx, dal.UpdateCustomerBillWorkflowParams{
		Status:    currStatus,
		CompanyID: companyId,
		Uid:       billUid,
		Status_2:  nextStatus,
		LastEmailSentAt: sql.NullTime{
			Time:  now,
			Valid: true,
		},
	})
	return err
}

func (w *InvoiceWorkflow) ShutDown(ctx context.Context) {
	_ = w.pgxConn.Close(ctx)
}
