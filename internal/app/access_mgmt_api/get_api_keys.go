package access_mgmt_api

import (
	"encoding/json"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"strings"
)

// Request Handler - GET /api-ky - Read a single post by :id.
func (amh *AccessMgmtHandler) getApiKeys(writer http.ResponseWriter, request *http.Request) {
	_, companyID, _, err := utils.GetUserIDCompanyIDAccountIDFromContext(request.Context())
	if err != nil {
		log.Errorf(" generateApiKey: couldnt get companyID from session..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	apiKeysDB, err := amh.db.GetCompanyAPIKeys(request.Context(), companyID)
	if err != nil {
		log.Errorf(" GetCompanyAPIKeys: %v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	var apiKeys []entities.ApiKey
	for _, apikeyDB := range apiKeysDB {
		apiKey := entities.ApiKey{Name: apikeyDB.Name,
			Status:     apikeyDB.Status,
			ExpiresOn:  apikeyDB.ExpiresOn,
			CreatedOn:  apikeyDB.DateCreated,
			AllowWrite: false,
			UID:        apikeyDB.Uid.UUID.String(),
		}
		if strings.Contains(string(apikeyDB.IamPolicy.Bytes), AllowWritePolicyName) {
			apiKey.AllowWrite = true
		}
		apiKeys = append(apiKeys, apiKey)
	}
	apiResponse := entities.ApiResponse{}
	apiResponse.Result = apiKeys
	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	err = enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode response")
		writer.WriteHeader(http.StatusInternalServerError)
	}
}
