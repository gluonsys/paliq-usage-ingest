package entities

import (
	"database/sql"
	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"paliq-usage/internal/pkg/dal"
	"time"
)

type StripeCredentials struct {
	AccessToken          string `json:"access_token,omitempty"`
	RefreshToken         string `json:"refresh_token,omitempty"`
	StripePublishableKey string `json:"stripe_publishable_key,omitempty"`
}

type FieldMapping struct {
	AccountId map[string]string `json:"account_id"`
	Account   map[string]string `json:"customer"`
	Product   map[string]string `json:"product"`
}

type IntegrationScheduleSQSMessage struct {
	CompanyID     int64          `json:"company_id"`
	CompanyUID    uuid.UUID      `json:"company_uid"`
	AppAccountID  string         `json:"app_account_id"`
	PartnerApp    dal.PartnerApp `json:"partner_app"`
	IntegrationID uuid.UUID      `json:"integration_id"`
	RequestedAt   time.Time      `json:"requested_at"`
	LastSyncAt    sql.NullTime   `json:"last_sync_at"`
	Attempt       int            `json:"attempt"`
	SyncType      string         `json:"sync_type"`
	SyncEntity    string         `json:"sync_entity"`
	Mapping       pgtype.JSONB   `json:"mapping"`
}

type IntegrationsAutoMergeAccountsSQSMessage struct {
	CompanyID   int64     `json:"companyID"`
	SyncEntity  string    `json:"sync_entity"`
	RequestedAt time.Time `json:"requestedAt"`
}

type Command struct {
	Target      string            `json:"target"`
	CommandName string            `json:"command_name"`
	CommandArgs map[string]string `json:"command_args"`
}
