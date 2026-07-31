package payment

import (
	"context"
	"encoding/json"
	"fmt"

	xendit "github.com/xendit/xendit-go/v7"
	"github.com/xendit/xendit-go/v7/invoice"
)

type XenditProvider struct {
	client        *xendit.APIClient
	callbackToken string
}

func NewXenditProvider(secretKey, callbackToken string) *XenditProvider {
	return &XenditProvider{
		client:        xendit.NewClient(secretKey),
		callbackToken: callbackToken,
	}
}

func (p *XenditProvider) CreateInvoice(req CreateInvoiceRequest) (string, error) {
	createReq := *invoice.NewCreateInvoiceRequest(req.ExternalID, req.Amount)
	createReq.SetPayerEmail(req.PayerEmail)
	createReq.SetDescription(req.Description)
	createReq.SetShouldSendEmail(true) // SKA-67: kirim email notifikasi ke customer (link invoice & konfirmasi lunas)

	resp, _, err := p.client.InvoiceApi.CreateInvoice(context.Background()).
		CreateInvoiceRequest(createReq).
		Execute()
	if err != nil {
		return "", fmt.Errorf("xendit create invoice failed: %w", err)
	}

	return resp.GetInvoiceUrl(), nil
}

// VerifyCallback dipakai nanti di SKA-23 (webhook handler) — detail lengkap
// nanti pas endpoint POST /webhooks/xendit dibikin. Sekarang cuma implementasi
// dasarnya biar interface Provider fully satisfied.
func (p *XenditProvider) VerifyCallback(payload []byte, callbackToken string) (WebhookResult, error) {
	if callbackToken != p.callbackToken {
		return WebhookResult{}, ErrInvalidCallbackToken
	}

	var cb invoice.InvoiceCallback
	if err := json.Unmarshal(payload, &cb); err != nil {
		return WebhookResult{}, fmt.Errorf("malformed webhook payload: %w", err)
	}

	return WebhookResult{
		ExternalID: cb.GetExternalId(),
		Status:     mapXenditStatus(cb.GetStatus()),
	}, nil
}

func mapXenditStatus(xenditStatus string) string {
	switch xenditStatus {
	case "PAID":
		return "paid"
	case "EXPIRED":
		return "failed"
	default:
		return "pending"
	}
}