package payment_test

import (
	"testing"

	"satuklik-backend/domain/payment"
)

// mockProvider satisfy interface payment.Provider tanpa nyentuh Xendit sama sekali.
type mockProvider struct {
	invoiceURL string
}

func (m *mockProvider) CreateInvoice(req payment.CreateInvoiceRequest) (string, error) {
	return m.invoiceURL, nil
}

func (m *mockProvider) VerifyCallback(payload []byte, callbackToken string) (payment.WebhookResult, error) {
	return payment.WebhookResult{}, nil
}

// processOrder mensimulasikan gimana nantinya order service manggil Provider —
// cuma lewat interface, gak tau itu Xendit atau bukan.
func processOrder(p payment.Provider, req payment.CreateInvoiceRequest) (string, error) {
	return p.CreateInvoice(req)
}

func TestProvider_SwappableWithMock(t *testing.T) {
	mock := &mockProvider{invoiceURL: "https://mock.test/invoice/123"}

	url, err := processOrder(mock, payment.CreateInvoiceRequest{
		ExternalID:  "ORD-test",
		Amount:      10000,
		PayerEmail:  "test@example.com",
		Description: "unit test",
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if url != "https://mock.test/invoice/123" {
		t.Fatalf("expected mock invoice url, got: %s", url)
	}
}