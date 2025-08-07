package usage_bill_creator

import (
	"bytes"
	"fmt"
	pdf "github.com/SebastiaanKlippert/go-wkhtmltopdf"
	log "github.com/sirupsen/logrus"
	"html/template"
	"math"
	"paliq-usage/internal/pkg/entities"
	"strings"
	"time"
)

const (
	BillLocationFormat = "%d/%s/%s/%s_%s/%s.pdf"
)

func GenerateBillPDFBytes(companyID int64, planID string, bill entities.BillDetailRestResponseEntity) (string, []byte, error) {
	htmlBuff := new(bytes.Buffer)
	billLocation := GetBillLocation(companyID, bill.ExternalCustomerID, planID, *bill.UID, bill.StartAt, bill.EndAt)
	t, err := template.New("bill_template").Funcs(funcMap).Parse(billTemplate)
	if err != nil {
		log.Errorf("%v", err)
		return "", nil, err
	}
	err = t.ExecuteTemplate(htmlBuff, "bill_template", bill)
	if err != nil {
		log.Errorf("%v", err)
		return "", nil, err
	}
	log.Infof("BillHTML: ->\n %s", htmlBuff.String())
	pdfBytes, err := htmlToSavedPDFBytes(htmlBuff)
	return billLocation, pdfBytes, err
}

func htmlToSavedPDFBytes(htmlBuff *bytes.Buffer) ([]byte, error) {
	pdfg, err := pdf.NewPDFGenerator()
	if err != nil {
		log.Errorf("NewPDFGenerator: %v", err)
		return nil, err
	}
	pdfg.AddPage(pdf.NewPageReader(htmlBuff))
	pdfg.PageSize.Set(pdf.PageSizeA4)
	pdfg.Dpi.Set(300)
	err = pdfg.Create()
	if err != nil {
		log.Errorf("Create: %v", err)
		return nil, err
	}
	return pdfg.Bytes(), nil
}

func GetBillLocation(companyID int64, accountUID, planID, billUID string, billingStartDate, billingEndDate time.Time) string {
	return fmt.Sprintf(BillLocationFormat, companyID, accountUID, planID, formatDate(billingStartDate), formatDate(billingEndDate), billUID)
}

func formatDate(timeStamp time.Time) string {
	//Define layout for formatting timestamp to string
	return timeStamp.Format("01-02-2006")
}

func sub(a, b float64) float64 {
	return math.Round((a-b)*100) / 100
}

func add(a, b float64) float64 {
	return math.Round((a+b)*100) / 100
}

func makePercent(proportioned float64) float64 {
	return math.Round((100*proportioned)*100) / 100
}

func serviceDescription(meters []*entities.MeterBillRestResponseEntity) string {
	var metrics strings.Builder
	for i, metric := range meters {
		metrics.WriteString(metric.MeterName)
		if i < len(meters)-1 {
			metrics.WriteString(",")
		}
	}
	return metrics.String()
}

var funcMap = template.FuncMap{
	"formatDate":         formatDate,
	"sub":                sub,
	"makePercent":        makePercent,
	"serviceDescription": serviceDescription,
	"add":                add,
}
