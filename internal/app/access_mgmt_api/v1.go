package access_mgmt_api

import (
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/utils"
)

const (
	AllowWritePolicyName = "-write-authorized"
)

func (amh *AccessMgmtHandler) getV1AccessMgmtRouter() *chi.Mux {
	v1AccessMgmtRouter := chi.NewRouter()
	v1AccessMgmtRouter.Get(getApiKeys, amh.getApiKeys) // GET get api - Read a single post by :id.
	v1AccessMgmtRouter.Post(generateApiKey, amh.generateApiKey)
	v1AccessMgmtRouter.Put(setApiKeyStatus, amh.setApiKeyStatus)
	v1AccessMgmtRouter.Delete(deleteApiKey, amh.deleteApiKey)
	return v1AccessMgmtRouter
}

func (amh *AccessMgmtHandler) setApiKeyStatus(writer http.ResponseWriter, request *http.Request) {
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
	status := chi.URLParam(request, statusParam)
	if status != ACTIVE && status != INACTIVE {
		log.Errorf(" change status company:%d key:%s status:%s", companyID, keyID, status)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	err = amh.db.UpdateApiKeyStatus(request.Context(),
		dal.UpdateApiKeyStatusParams{
			CompanyID: companyID,
			Uid:       uuid.NullUUID{Valid: true, UUID: keyUID},
			Status:    status,
		})
	if err != nil {
		log.Errorf(" UpdateApiKeyStatus company:%d key:%s %v", companyID, keyID, err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	writer.WriteHeader(http.StatusOK)
}
