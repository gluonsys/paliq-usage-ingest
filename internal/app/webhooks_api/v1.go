package webhooks_api

import (
	"github.com/go-chi/chi/v5"
)

func (wh *WebhookHandler) getV1Router() *chi.Mux {
	v1Router := chi.NewRouter()
	v1Router.Post(stripeWebhook, wh.handleStripeWebhook)
	return v1Router
}
