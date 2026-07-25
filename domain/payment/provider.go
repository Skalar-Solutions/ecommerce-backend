package payment

import "errors"

var ErrInvalidCallbackToken = errors.New("invalid callback token")

type CreateInvoiceRequest struct {
	ExternalID  string
	Amount      float64
	PayerEmail  string
	Description string
}

// WebhookResult hasil verifikasi & parsing callback, status udah dimapping
// ke internal ("pending"/"paid"/"failed"), bukan status mentah dari gateway.
type WebhookResult struct {
	ExternalID string
	Status     string
}

type Provider interface {
	CreateInvoice(req CreateInvoiceRequest) (invoiceURL string, err error)
	VerifyCallback(payload []byte, callbackToken string) (WebhookResult, error)
}