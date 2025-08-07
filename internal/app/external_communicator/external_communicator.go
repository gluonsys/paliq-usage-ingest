package external_communicator

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/aws/aws-lambda-go/events"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v4"
	"github.com/mitchellh/mapstructure"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"paliq-usage/internal/pkg/utils"
	"strings"
)

type ExternalCommunicator struct {
	db       *dal.Queries
	pgxConn  *pgx.Conn
	jcClient *job_control.JobControlClient
}

func NewExternalCommunicator(ctx context.Context, cfg *configs.Config, opts ...func(s *ExternalCommunicator)) (*ExternalCommunicator, error) {
	a := &ExternalCommunicator{}

	jcClient, err := job_control.NewJobControlClient(cfg.JobControlTable, cfg.Region)
	if err != nil {
		log.Error("Could not initialize the TypedJob Control client..", err)
		return nil, err
	}
	a.jcClient = jcClient
	dbPassword, err := utils.GetParameterWithDecryption(cfg.DbPasswordStore)
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, dbPassword, strings.Split(cfg.DbUrl, ":")[0], cfg.DbPort, cfg.DbName)
	pgxConn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		log.Error("Could not initialize ExternalCommunicator: : Failed connecting to Postgres App DB", err)
		return nil, err
	}
	a.pgxConn = pgxConn
	queries := dal.New(pgxConn)
	a.db = queries
	return a, nil
}

func (ec *ExternalCommunicator) ConsumeSQSEvent(ctx context.Context, events *events.SQSEvent) error {
	log.Debug("Event: ", events)
	for _, record := range events.Records {
		func() {
			message := &entities.ExternalCommunicationEvent{}
			err := json.Unmarshal([]byte(record.Body), message)
			var companyID int64
			var addressees []string
			var jobKey string
			var emailContent string
			if err != nil {
				log.Error("invalid json in message.", record.Body)
				return
			}
			switch message.EventType {
			case entities.ExternalEventTypeBillAvailable:
				eventContent := message.EventContent.(map[string]interface{})
				billEvent := entities.BillAvailableEvent{}
				cfg := &mapstructure.DecoderConfig{
					Metadata: nil,
					Result:   &billEvent,
					TagName:  "json",
				}
				decoder, err := mapstructure.NewDecoder(cfg)
				if err != nil {
					log.Errorf("mapstructure newdecoder error: %v ", err)
				}
				err = decoder.Decode(eventContent)
				if err != nil {
					log.Errorf("mapstructure decoding error: %v ", err)
				}
				companyID = billEvent.CompanyID
				jobKey = "BILL-" + billEvent.BillUID.String()
				log.Infof("billEvent:  %v", billEvent)
				emailContent, addressees = ec.getBillingEmailInfo(ctx, billEvent)
				break
			case entities.ExternalEventMetricPostProcessing:
				postProcEvent := message.EventContent.(entities.MetricPostProcessingEvent)
				companyID = postProcEvent.CompanyID
				jobKey = "MPOSTPRC-" + postProcEvent.JobID
				emailContent, addressees = ec.getMetricsPostProcessingEmailInfo(postProcEvent)
				break
			default:
				log.Errorf(" event type %s not supported", message.EventType)
				return
			}

			var ownerID string
			if !ec.canProceed(companyID, jobKey, &ownerID) {
				return
			}
			defer ec.release(companyID, jobKey, ownerID)
			if err = ec.sendMail(emailContent, addressees); err != nil {
				log.Errorf(" Error Sending communication  %v,    %v", message, err)
			}
		}()
	}
	return nil
}

func (ec *ExternalCommunicator) getBillingEmailInfo(ctx context.Context, billAvailableEvent entities.BillAvailableEvent) (string, []string) {
	email, err := ec.db.GetCustomerBillCommunicationsInfo(ctx,
		dal.GetCustomerBillCommunicationsInfoParams{
			CompanyID: billAvailableEvent.CompanyID,
			Uid:       uuid.NullUUID{UUID: billAvailableEvent.CustomerUID, Valid: true},
		})
	if err != nil {
		log.Errorf("GetCustomerBillCommunicationsInfo: %d, %s, %v", billAvailableEvent.CompanyID, billAvailableEvent.CustomerUID, err)
		return "", nil
	}
	message := strings.Builder{}
	message.WriteString(fmt.Sprintf(" Hello,\n Here is your bill from %s to %s. \n", billAvailableEvent.Detail.StartAt, billAvailableEvent.Detail.EndAt))
	for _, serviceBill := range billAvailableEvent.Detail.BilledServices {
		message.WriteString(serviceBill.ServiceName)
		message.WriteString("\t")
		message.WriteString(fmt.Sprintf("$%d", serviceBill.Charges))
		message.WriteString("\n\n")
	}
	message.WriteString(" Thank you,\n Company Here")
	log.Infof(" emailContent:%s,  addressees:%v, is email valid:%v", message.String(), email.String, email.Valid)
	return message.String(), []string{email.String}
}

func (ec *ExternalCommunicator) getMetricsPostProcessingEmailInfo(metricsPostProcessingEvent entities.MetricPostProcessingEvent) (string, []string) {
	return "", nil
}
func (ec *ExternalCommunicator) Shutdown(ctx context.Context) {
	ec.pgxConn.Close(ctx)
}
