package access_mgmt_api

import (
	"encoding/json"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

const (
	passwordLength         = 64
	ACTIVE                 = "active"
	INACTIVE               = "inactive"
	DuplicateKeyConstraint = "uq_company_key_name"
)

func (amh *AccessMgmtHandler) generateApiKey(writer http.ResponseWriter, request *http.Request) {
	_, companyID, _, err := utils.GetUserIDCompanyIDAccountIDFromContext(request.Context())
	if err != nil {
		log.Errorf(" generateApiKey: couldnt get companyID from session..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	generateApiKeyRequest := entities.GenerateApiKeyRequest{}
	d := json.NewDecoder(request.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(&generateApiKeyRequest); err != nil {
		log.Errorf("Incorrect API Key request %s", err)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	keyValue, err := utils.GenerateRandomString(passwordLength)
	if err != nil {
		log.Errorf(" GenerateRandomString: %v", err)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	hashSaltBytes, err := utils.GetHashSalt(amh.apiKeySecret, amh.region)
	if err != nil {
		log.Errorf(" getHashSalt: %v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	keyHash, err := utils.HashPassword(keyValue, hashSaltBytes)
	if err != nil {
		log.Errorf(" HashPassword: %v", err)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	now := time.Now()

	saveApiKeyParams := dal.SaveApiKeyParams{
		CompanyID:   companyID,
		Name:        generateApiKeyRequest.Name,
		KeyHash:     []byte(keyHash),
		DateCreated: now,
		ExpiresOn:   generateApiKeyRequest.ExpiresOn,
		Status:      ACTIVE,
	}

	policyDocumentLocations := amh.buildPolicyDocumentLocations(generateApiKeyRequest.AllowWrite)
	err = saveApiKeyParams.IamPolicy.Set(policyDocumentLocations)

	if err != nil {
		log.Errorf(" while marhsalling policy document: %v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	err = amh.db.SaveApiKey(request.Context(), saveApiKeyParams)

	if err != nil {
		log.Errorf(" SaveApiKey: %v", err)
		if strings.Contains(err.Error(), DuplicateKeyConstraint) {
			writer.WriteHeader(http.StatusBadRequest)
			writer.Write([]byte("A key with this name already exists!"))
			return
		}
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	apiKey := entities.ApiKey{
		Value:      keyValue,
		ExpiresOn:  generateApiKeyRequest.ExpiresOn,
		Status:     ACTIVE,
		Name:       generateApiKeyRequest.Name,
		CreatedOn:  now,
		AllowWrite: generateApiKeyRequest.AllowWrite,
	}
	apiResponse := entities.ApiResponse{}
	apiResponse.Result = apiKey
	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	err = enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode response")
		writer.WriteHeader(http.StatusInternalServerError)
	}
}

func (amh *AccessMgmtHandler) buildPolicyDocumentLocations(allowWrite bool) entities.PolicyDocumentData {
	policyLocations := entities.PolicyDocumentData{}
	var policyNames []string
	if allowWrite {
		policyNames = append(policyNames, amh.allowWritePolicyName)
	} else {
		policyNames = append(policyNames, amh.readOnlyPolicyName)
	}
	policyLocations.PolicyNames = policyNames
	return policyLocations
}
