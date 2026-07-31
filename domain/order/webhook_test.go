package order_test

import (
	"errors"
	"testing"

	"satuklik-backend/domain/order"
	"satuklik-backend/domain/payment"
)

type fakeOrderRepo struct {
	orders map[string]*order.Order
}

func newFakeOrderRepo() *fakeOrderRepo {
	return &fakeOrderRepo{orders: map[string]*order.Order{
		"ORD-1": {OrderID: "ORD-1", PaymentStatus: order.PaymentPending},
		"ORD-2": {OrderID: "ORD-2", PaymentStatus: order.PaymentPending},
		"ORD-3": {OrderID: "ORD-3", PaymentStatus: order.PaymentPaid},
	}}
}

func (f *fakeOrderRepo) Create(o *order.Order) error { return nil }

func (f *fakeOrderRepo) GetByID(id string) (*order.Order, error) {
	o, ok := f.orders[id]
	if !ok {
		return nil, order.ErrNotFound
	}
	return o, nil
}

func (f *fakeOrderRepo) UpdateInvoiceURL(id, url string) error { return nil }

func (f *fakeOrderRepo) UpdatePaymentStatus(id string, status order.PaymentStatus) error {
	o, ok := f.orders[id]
	if !ok {
		return order.ErrNotFound
	}
	if o.PaymentStatus == order.PaymentPending || o.PaymentStatus == status {
		o.PaymentStatus = status
	}
	return nil
}

func (f *fakeOrderRepo) ListAll() ([]order.Order, error) {
	orders := make([]order.Order, 0, len(f.orders))
	for _, o := range f.orders {
		orders = append(orders, *o)
	}
	return orders, nil
}

func (f *fakeOrderRepo) UpdateFulfillmentStatus(id string, status order.FulfillmentStatus) error {
	o, ok := f.orders[id]
	if !ok {
		return order.ErrNotFound
	}
	o.FulfillmentStatus = status
	return nil
}

type fakeProvider struct {
	validToken string
	result     payment.WebhookResult
	parseErr   error
}

func (f *fakeProvider) CreateInvoice(req payment.CreateInvoiceRequest) (string, error) {
	return "", nil
}

func (f *fakeProvider) VerifyCallback(payload []byte, callbackToken string) (payment.WebhookResult, error) {
	if callbackToken != f.validToken {
		return payment.WebhookResult{}, payment.ErrInvalidCallbackToken
	}
	if f.parseErr != nil {
		return payment.WebhookResult{}, f.parseErr
	}
	return f.result, nil
}

func TestProcessWebhook(t *testing.T) {
	tests := []struct {
		name        string
		token       string
		result      payment.WebhookResult
		parseErr    error
		wantErr     bool
		wantStatus  order.PaymentStatus
		checkOrder  string
	}{
		{"paid pertama kali", "valid-token", payment.WebhookResult{ExternalID: "ORD-1", Status: "paid"}, nil, false, order.PaymentPaid, "ORD-1"},
		{"paid retry - idempotent", "valid-token", payment.WebhookResult{ExternalID: "ORD-3", Status: "paid"}, nil, false, order.PaymentPaid, "ORD-3"},
		{"expired jadi failed", "valid-token", payment.WebhookResult{ExternalID: "ORD-2", Status: "failed"}, nil, false, order.PaymentFailed, "ORD-2"},
		{"pending tetap pending", "valid-token", payment.WebhookResult{ExternalID: "ORD-1", Status: "pending"}, nil, false, order.PaymentPending, "ORD-1"},
		{"invalid token", "wrong-token", payment.WebhookResult{}, nil, true, "", ""},
		{"malformed payload", "valid-token", payment.WebhookResult{}, errors.New("malformed"), true, "", ""},
		{"order tidak ditemukan", "valid-token", payment.WebhookResult{ExternalID: "ORD-UNKNOWN", Status: "paid"}, nil, true, "", ""},
		{"anti-regresi: paid gak boleh turun ke pending", "valid-token", payment.WebhookResult{ExternalID: "ORD-3", Status: "pending"}, nil, false, order.PaymentPaid, "ORD-3"},
		{"empty token ditolak", "", payment.WebhookResult{}, nil, true, "", ""},
		{"expired retry - idempotent", "valid-token", payment.WebhookResult{ExternalID: "ORD-2", Status: "failed"}, nil, false, order.PaymentFailed, "ORD-2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeOrderRepo()
			provider := &fakeProvider{validToken: "valid-token", result: tt.result, parseErr: tt.parseErr}
			svc := order.NewService(repo, nil, provider)

			err := svc.ProcessWebhook([]byte(`{}`), tt.token)

			if tt.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.checkOrder != "" {
				o, _ := repo.GetByID(tt.checkOrder)
				if o.PaymentStatus != tt.wantStatus {
					t.Fatalf("expected status %s, got %s", tt.wantStatus, o.PaymentStatus)
				}
			}
		})
	}
}