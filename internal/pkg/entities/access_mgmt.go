package entities

import "time"

type GenerateApiKeyRequest struct {
	AllowWrite bool      `json:"allow_write,omitempty"`
	Name       string    `json:"name,omitempty"`
	ExpiresOn  time.Time `json:"expires_on"`
}

type ApiPermission struct {
	ApiVersion         string `json:"api_version,omitempty"`
	ApiName            string `json:"api_name,omitempty"`
	ApiEndpoint        string `json:"api_endpoint,omitempty"`
	AllowedHttpActions string `json:"allowed_http_actions,omitempty"`
	DeniedHttpActions  string `json:"denied_http_actions,omitempty"`
}

type ApiKey struct {
	UID        string    `json:"uid,omitempty"`
	Value      string    `json:"value,omitempty"`
	AllowWrite bool      `json:"allow_write"`
	Status     string    `json:"status,omitempty"`
	ExpiresOn  time.Time `json:"expires_on"`
	Name       string    `json:"name,omitempty"`
	CreatedOn  time.Time `json:"created_on"`
}

type PolicyDocument struct {
	Version   string           `json:"version,omitempty"`
	Statement []StatementEntry `json:"statement,omitempty"`
}

type StatementEntry struct {
	Effect   string   `json:"effect,omitempty"`
	Action   []string `json:"action,omitempty"`
	Resource string   `json:"resource,omitempty"`
}

type PolicyDocumentData struct {
	PolicyNames    []string       `json:"policy_names,omitempty"`
	PolicyIds      []string       `json:"policy_ids,omitempty"`
	PolicyDocument PolicyDocument `json:"policy_document"`
}
