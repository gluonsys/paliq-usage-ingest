package analytics_api

import (
	"github.com/go-chi/chi/v5"
)

func (ah *AnalyticsHandler) getV1AnalyticsRouter() *chi.Mux {
	v1AnalyticsRouter := chi.NewRouter()
	v1AnalyticsRouter.Post(getUsagePatterns, ah.getUsagePatterns)
	v1AnalyticsRouter.Post(getTotalConsumption, ah.getTotalConsumption)
	v1AnalyticsRouter.Post(getMonthlyConsumptionByCustomer, ah.getMonthlyByCustomer)
	v1AnalyticsRouter.Post(getMonthlyConsumptionByService, ah.getMonthlyByService)
	return v1AnalyticsRouter
}
