package access_mgmt_api

import (
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/utils"
)

func (amh *AccessMgmtHandler) deleteApiKey(writer http.ResponseWriter, request *http.Request) {
	_, companyID, _, err := utils.GetUserIDCompanyIDAccountIDFromContext(request.Context())
	if err != nil {
		log.Errorf(" generateApiKey: couldnt get companyID from session..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	keyID := chi.URLParam(request, keyIDParam)
	keyUID, err := uuid.Parse(keyID)
	if err != nil {
		log.Errorf(" uuid.Parse company:%d key:%s %v", companyID, keyID, err)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	err = amh.db.DeleteApiKey(request.Context(),
		dal.DeleteApiKeyParams{
			CompanyID: companyID,
			Uid:       uuid.NullUUID{Valid: true, UUID: keyUID},
		})
	if err != nil {
		log.Errorf(" DeleteApiKey company:%d key:%s %v", companyID, keyID, err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	writer.WriteHeader(http.StatusOK)
}
