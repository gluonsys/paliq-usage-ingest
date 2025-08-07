package job_control

import (
	"strconv"
	"strings"
)

const (
	Separator                           = "|"
	MetricsFileIngesterPrefix           = "MINGEST"
	CustomerFileIngesterPrefix          = "CINGEST"
	metricsAggregatorPrefix             = "METAGG"
	metricsAggregatorSchedulerPrefix    = "METAGGSCH"
	metricsLoaderPrefix                 = "METLOAD"
	billingCreatorPrefix                = "BILLCREATE"
	billingReconciliatorPrefix          = "BILLRECONCILE"
	externalCommunicatorPrefix          = "EXCOM"
	integrationRetrieverPrefix          = "INTRETRV"
	integrationAccountsAutoMergerPrefix = "INTAAMRGR"
	meterAutoCreatePrefix               = "METNEW"
)

type TypedJobCompositeKey struct {
	CompanyID  int64  `dynamodbav:"CID"`
	TypedJobID string `dynamodbav:"TypedJobID"`
}

func GetCustomersFileIngesterJobKey(companyID int64, jobID string) TypedJobCompositeKey {
	return TypedJobCompositeKey{CompanyID: companyID, TypedJobID: strings.Join([]string{CustomerFileIngesterPrefix, jobID}, Separator)}
}

func GetMetricsFileIngesterJobKey(companyID int64, jobID string) TypedJobCompositeKey {
	return TypedJobCompositeKey{CompanyID: companyID, TypedJobID: strings.Join([]string{MetricsFileIngesterPrefix, jobID}, Separator)}
}

func GetMetricsAggregatorJobKey(companyID int64, jobID string) TypedJobCompositeKey {
	return TypedJobCompositeKey{CompanyID: companyID, TypedJobID: strings.Join([]string{metricsAggregatorPrefix, jobID}, Separator)}
}

func GetMetricsAggregatorSchedulerJobKey(companyID int64, jobID string) TypedJobCompositeKey {
	return TypedJobCompositeKey{CompanyID: companyID, TypedJobID: strings.Join([]string{metricsAggregatorSchedulerPrefix, jobID}, Separator)}
}

func GetBillingCreatorJobKey(companyID int64, jobID string) TypedJobCompositeKey {
	return TypedJobCompositeKey{CompanyID: companyID, TypedJobID: strings.Join([]string{billingCreatorPrefix, jobID}, Separator)}
}

func GetExternalCommunicatorJobKey(companyID int64, jobID string) TypedJobCompositeKey {
	return TypedJobCompositeKey{CompanyID: companyID, TypedJobID: strings.Join([]string{externalCommunicatorPrefix, jobID}, Separator)}
}

func GetIntegrationRetrieverJobKey(companyID int64, jobID string) TypedJobCompositeKey {
	return TypedJobCompositeKey{CompanyID: companyID, TypedJobID: strings.Join([]string{integrationRetrieverPrefix, jobID}, Separator)}
}

func GetIntegrationAccountsAutoMergerJobKey(companyID int64, jobID string) TypedJobCompositeKey {
	return TypedJobCompositeKey{CompanyID: companyID, TypedJobID: strings.Join([]string{integrationAccountsAutoMergerPrefix, jobID}, Separator)}
}

func GetMeterAutoCreateJobKey(companyID int64) TypedJobCompositeKey {
	jobID := strconv.FormatInt(companyID, 10)
	return TypedJobCompositeKey{CompanyID: companyID, TypedJobID: strings.Join([]string{meterAutoCreatePrefix, jobID}, Separator)}
}

func GetBillingReconciliatorJobKey(companyID int64, jobID string) TypedJobCompositeKey {
	return TypedJobCompositeKey{CompanyID: companyID, TypedJobID: strings.Join([]string{billingCreatorPrefix, jobID}, Separator)}
}
