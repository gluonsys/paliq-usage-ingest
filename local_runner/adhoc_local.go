package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"github.com/aws/aws-sdk-go/service/dynamodb/expression"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"math/rand"
	"net/http"
	"os"
	"paliq-usage/configs"
	"paliq-usage/internal/app/usage_api"
	"paliq-usage/internal/app/usage_file_ingester"
	"paliq-usage/internal/pkg/dynamo_dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"paliq-usage/internal/pkg/kinesis_lib"
	"paliq-usage/internal/pkg/s3_lib"
	"paliq-usage/internal/pkg/utils"
	"strconv"
	"strings"
	"time"
)

type TestUID struct {
	Val uuid.UUID `json:"val"`
}

func main() {
	pstTZ, _ := time.LoadLocation("america/los_angeles")
	now := time.Now()
	fmt.Println("East Coast: ", utils.DefaultTimeZone)
	fmt.Println("West Coast:", pstTZ)
	fmt.Println(utils.RoundDownToMonthStart(now, 1, utils.DefaultTimeZone))
	fmt.Println(utils.RoundDownToMonthStart(now, 1, pstTZ))
	fmt.Println(utils.RoundDownToMonthStart(now, 1, time.UTC))
	generateCSV()
}

//testFraction()
//httpServe()

//fmt.Println(utils.RoundDownToMonthStart(time.Now(), 3))
//fmt.Println(utils.RoundDownToMonthStart(time.Now(), 2))
//fmt.Println(utils.RoundDownToMonthStart(time.Now(), 1))
//fmt.Println(utils.RoundDownToMonthStart(time.Now(), 0))

func testFraction() {
	salesTaxPercent := .08
	salesTaxPercentAdded := 1.0 + salesTaxPercent
	salesTaxAdded, salesTaxAddedDeno := utils.GetIntNumeratorAndFactor(salesTaxPercentAdded)
	fmt.Println("salesTaxAdded: ", salesTaxAdded, "  salesTaxAddedDeno:", salesTaxAddedDeno)

	perPrice := 1.2345
	price, priceDeno := utils.GetIntNumeratorAndFactor(perPrice)
	fmt.Println("price: ", price, "  priceDeno:", priceDeno)
	perUnit := 4
	unit, unitDeno := utils.GetIntNumeratorAndFactor(1.00 / float64(perUnit))
	fmt.Println("unit: ", unit, "  unitDeno:", unitDeno)
	usage := 34.0912
	usageNonFactored, usageDeno := utils.GetIntNumeratorAndFactor(usage)
	fmt.Println("usageNonFactored: ", usageNonFactored, "  usageDeno:", usageDeno)
	totalNonFactoredCents := salesTaxAdded * price * unit * usageNonFactored
	fmt.Println("numerator:", totalNonFactoredCents)
	totalDeno := salesTaxAddedDeno + priceDeno + unitDeno + usageDeno
	fmt.Println("totalDeno:", totalDeno)

}

func httpServe() {
	//dbPassword, err := utils.GetParameterWithDecryption(cfg.DbPasswordStore)
	//connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, dbPassword, strings.Split(cfg.DbUrl, ":")[0], cfg.DbPort, cfg.DbName)
	config := &configs.Config{
		Environment:              "e2e",
		Region:                   "us-west-2",
		MetricsKinesisStream:     "Paliq-Metrics_Stream-e2e",
		MetricsIngestionBucket:   "metrics-upload.e2e.paliq.io",
		CustomersIngestionBucket: "hello",
		DbUrl:                    "paliq-e2e.cl6kr4vcscuu.us-west-2.rds.amazonaws.com",
		DbPort:                   5432,
		DbPasswordStore:          "/paliq/db/password",
		DbName:                   "paliq",
		DbUser:                   "paliq",
	}

	h, err := usage_api.RouteEndPoints(config,
		func(u *usage_api.UsageHandler) { u.S3Client = &s3_lib.S3Client{} },
		func(u *usage_api.UsageHandler) { u.KinesisClient = &kinesis_lib.Client{} },
	)

	if err != nil {
		log.Fatalf("Error starting the http handler lambda #{err")
	}
	http.ListenAndServe(":333", h)
}
func billingMessage() {
	companyID := int64(1)
	billingSequence := int32(1)
	billingScheduleID := "dhjdhjd"
	now := time.Now()
	billingPlanID, _ := uuid.Parse("d475c63c-f84d-467c-9ba8-11f55d2766f8")
	customerID, _ := uuid.Parse("acf163de-d1d8-421e-a0cf-87a15651391a")
	sqsMsg := entities.BillingScheduleSQSMessage{
		CompanyID:          &companyID,
		BillingSequence:    &billingSequence,
		BillingEndDate:     now,
		CustomerPlanID:     billingPlanID,
		BillingStartDate:   utils.RoundDownToMonthStart(now, 2, utils.DefaultTimeZone),
		CustomerID:         customerID,
		BillingScheduleUID: &billingScheduleID,
		ScheduleType:       utils.BillingScheduleWithCustomerPlan,
	}
	sqsMsgBytes, _ := json.Marshal(sqsMsg)
	aF, _ := os.Create("billing_schedule_msg.json")
	aF.Write(sqsMsgBytes)
	aF.Close()
}

func mergeCommaSeparatedStrings(a, b string) string {
	merged := make(map[string]bool)
	rv := strings.Builder{}
	aA := strings.Split(a, ",")
	bA := strings.Split(b, ",")
	for _, aElement := range aA {
		merged[strings.TrimSpace(aElement)] = true
	}
	for _, bElement := range bA {
		merged[strings.TrimSpace(bElement)] = true
	}
	for element, _ := range merged {
		rv.WriteString(element)
		rv.WriteString(",")
	}
	log.Infof("mergeCommaSeparatedStrings %s \t %s \t %s", a, b, rv.String())
	return strings.TrimSuffix(rv.String(), ",")
}

func pickupJob() {
	key := job_control.GetMetricsFileIngesterJobKey(int64(1), "4307cad3-ded7-4c89-a431-1439fbd87351")
	now := time.Now().Unix()
	updateExpr := expression.UpdateBuilder{}
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldStatus), expression.Value(job_control.JobStatusActive))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldUpdatedAt), expression.Value(now))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldExpiresAt), expression.Value(now+job_control.JobFinalExpiresInDays*24*60*60))
	condJobStatusExpr := expression.Name(job_control.DynamoFieldStatus).Equal(expression.Value(job_control.JobStatusWaitingFileUpload)).Or(expression.Name(job_control.DynamoFieldStatus).Equal(expression.Value(job_control.JobStatusRetry)))
	jc, err := dynamo_dal.NewDalClient("job-control-e2e-us-west-2", "us-west-2")
	if err != nil {
		log.Fatal(err)
	}
	log.Println(key)
	jc.Update(key, updateExpr, &condJobStatusExpr)

}

func generateJson() {

	agg := entities.AggregationScheduleSQSMessage{}
	agg.CompanyID = int64(1)
	agg.BeginAt = time.Unix(int64(-99999), 0)
	agg.EndAt = time.Now()
	agg.MeterGroup = "sms_group"
	agg.Attempt = 0
	agg.RequestedAt = time.Now().Unix()
	sm :=
		entities.ServiceMeterKey{
			MeterGroup:  "sms_group",
			MeterKey:    "d_count_key",
			Aggregation: "sum",
			AggregateOn: "mv2",
			GroupBy:     []string{"K2", "K3"},
		}

	var sma []entities.ServiceMeterKey
	sma = append(sma, sm)
	agg.MeterKeys = sma
	aggBytes, _ := json.Marshal(agg)
	aF, _ := os.Create("msg.json")
	aF.Write(aggBytes)
	f, err := os.Create("metrics.json")

	if err != nil {
		log.Fatal(err)
	}

	defer f.Close()
	var uuids []string
	for i := 0; i < 1000; i++ {
		//uuid, _ := uuid.Parse("9cc65d05-a5e6-49e9-bd62-13f30dea4d91")
		uuids = append(uuids, "9cc65d05-a5e6-49e9-bd62-13f30dea4d91")
	}

	phoneNumbers := []string{"555-555-5555", "655-555-5555", "755-555-5555", "855-555-5555", "955-555-5555", "565-555-5555", "575-555-5555", "585-555-5555", "595-555-5555"}

	meterGroup := "sms_group"
	for i := 0; i < 200000; i++ {
		metricRecord := entities.MetricRecord{}
		timeStamp := time.Unix(int64(time.Now().Unix()-int64(i*3600)), 0)
		eventID := uuid.New().String()
		customerAccountID := uuids[rand.Intn(10000)/1000]
		dimensions := make(map[string]interface{})
		dimensions["phone_no"] = phoneNumbers[rand.Intn(10000)%9]
		dimensions["inbound_message_count"] = rand.Intn(100)
		dimensions["outbound_message_count"] = rand.Intn(100)
		metricRecord.Time = timeStamp
		metricRecord.MeterGroup = &meterGroup
		metricRecord.EventID = &eventID
		metricRecord.ExternalCustomerID = &customerAccountID
		metricRecord.Attributes = dimensions
		bytes, _ := json.Marshal(metricRecord)

		_, err2 := f.WriteString(fmt.Sprintf("%s\n", string(bytes)))
		if err2 != nil {
			log.Fatal(err2)
		}
	}

	fmt.Println("done")

}

func generateCSV() {
	f, err := os.Create("metrics.csv")

	if err != nil {
		log.Fatal(err)
	}

	defer f.Close()
	var uuids []string
	for i := 0; i < 1; i++ {
		uuids = append(uuids, "DEMO-677GHY788")
	}

	header := []string{usage_file_ingester.FixedColumnTimestamp,
		usage_file_ingester.FixedColumnEventID,
		usage_file_ingester.FixedColumnCustomerAccountID,
		usage_file_ingester.FixedColumnMeterGroup,
		usage_file_ingester.FixedColumnMeterKey,
		"out_calls",
		"in_calls",
	}
	meterGroup := "program_api"

	csvWriter := csv.NewWriter(f)
	defer csvWriter.Flush()
	customerAccountIDS := []string{"INT123", "7878"}
	csvWriter.Write(header)
	now := time.Now()
	monthStart := utils.RoundDownToMonthStart(now, 1, utils.DefaultTimeZone)
	log.Info("Now: ", now)
	log.Info("monthSTats: ", monthStart)
	//monthStartUnix := monthStart.Unix()
	//diff := int64(now.Unix()-monthStartUnix) - 60000
	//log.Info(diff)
	endAt := now.Add(-60 * 24 * 7 * time.Minute)
	for i := 0; i < 1000000; i++ {
		timeStamp := time.Unix(endAt.Unix()-2*int64(i), 0)
		eventID := uuid.New().String()
		customerAccountID := customerAccountIDS[i%2]
		row := []string{timeStamp.Format(time.RFC3339),
			eventID,
			customerAccountID,
			meterGroup,
			"",
			strconv.Itoa(rand.Intn(100000) % 9),
			strconv.Itoa(rand.Intn(10000000) % 9),
		}
		//fmt.Println("Writing row:\n", row)
		csvWriter.Write(row)
	}

	fmt.Println("done")
}

/*billingMessage()
now := time.Now().Add(-22 * time.Hour)
fmt.Println(now)
//beginAt := time.Now().Add(-267 * 24 * time.Hour)

fmt.Println(" MonthRoundDown\n", utils.RoundDownToMonthStart(now, 2))
fmt.Println(now)
/*fmt.Println(beginAt)
fmt.Println(utils.MonthSpan(beginAt, now))
fmt.Println(utils.RoundDownToHours(now, 0))
fmt.Println(utils.RoundUpToHours(now, 1))

generateCSV()*/

var billJson = `
 {
        "external_customer_id": "156-7878-8898",
        "customer_name": "Test Company - MC",
        "uid": null,
        "bill_number": "BillNumberXYZ123",
        "billing_email": "billToMe@mycompany.com",
        "status": null,
        "billing_date": "2022-10-30T21:38:50.195857716Z",
        "due_date": "2022-11-29T21:38:50.195857716Z",
        "start_at": "2022-10-01T00:00:00Z",
        "end_at": "2022-10-30T21:38:50.195857716Z",
        "charges": 4.52,
        "credits": 0,
        "sub_total": 4.07,
        "total": 4.11,
        "discount": 0.45,
        "discount_percent": 10,
        "sales_tax_percent": 0.01,
        "tax": 0.04,
        "billed_services": [
            {
                "service_name": "Programmable Voice",
                "service_uid": "4d1fd9b9-fc3d-44ea-a30d-d580bdbba71d",
                "charges": 4.52,
                "discount": 0.45,
                "billed_meters": [
                    {
                        "meter_name": "Make a call",
                        "meter_usage": 276,
                        "charges": 2.06,
                        "discount": 0.2
                    },
                    {
                        "meter_name": "Receive a call",
                        "meter_usage": 164,
                        "charges": 2.46,
                        "discount": 0.25
                    }
                ]
            }
        ],
        "applied_credits": null,
        "plan_name": "Programmable Voice - Pay as you go plan",
        "plan_id": "",
        "currency_code": "USD",
        "currency_symbol": "$"
    }
`
