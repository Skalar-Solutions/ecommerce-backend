package order

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"satuklik-backend/domain/payment"
	"satuklik-backend/domain/product"
)

var (
	ErrProductNotFound   = errors.New("product not found")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrForbidden         = errors.New("forbidden")
)

type Service struct {
	orderRepo   Repository
	productRepo product.Repository
	provider    payment.Provider
}

func NewService(orderRepo Repository, productRepo product.Repository, provider payment.Provider) *Service {
	return &Service{orderRepo: orderRepo, productRepo: productRepo, provider: provider}
}

type CreateOrderInput struct {
	ProductID       int64
	Qty             int
	PayerEmail      string
	FullName        string
	PhoneNumber     string
	ShippingAddress string
	City            string
	PostalCode      string
}

func (s *Service) CreateOrder(input CreateOrderInput) (*Order, error) {
	p, err := s.productRepo.GetByID(input.ProductID)
	if err != nil {
		if errors.Is(err, product.ErrNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}

	if input.Qty > p.StockQty {
		return nil, ErrInsufficientStock
	}

	subtotal := p.Price * float64(input.Qty)

	o := &Order{
		OrderID:           generateOrderID(),
		ProductID:         p.ID,
		ProductName:       p.Name,
		UnitPrice:         p.Price,
		Qty:               input.Qty,
		Subtotal:          subtotal,
		PayerEmail:        input.PayerEmail,
		FullName:          input.FullName,
		PhoneNumber:       input.PhoneNumber,
		ShippingAddress:   input.ShippingAddress,
		City:              input.City,
		PostalCode:        input.PostalCode,
		PaymentStatus:     PaymentPending,
		FulfillmentStatus: FulfillmentPending,
	}

	if err := s.orderRepo.Create(o); err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	invoiceURL, err := s.provider.CreateInvoice(payment.CreateInvoiceRequest{
		ExternalID:  o.OrderID,
		Amount:      subtotal,
		PayerEmail:  o.PayerEmail,
		Description: fmt.Sprintf("Pembayaran %s - %s", o.OrderID, o.ProductName),
	})
	if err != nil {
		// Order tetep ada di DB (pending, invoice_url NULL) - lihat catatan
		// desain di atas soal kenapa gak pake status baru di luar CHECK constraint.
		return o, fmt.Errorf("order created but invoice creation failed: %w", err)
	}

	o.InvoiceURL = &invoiceURL
	if err := s.orderRepo.UpdateInvoiceURL(o.OrderID, invoiceURL); err != nil {
		return o, fmt.Errorf("order & invoice created but failed to save invoice_url: %w", err)
	}

	return o, nil
}

func (s *Service) GetOrder(orderID, requesterEmail, requesterRole string) (*Order, error) {
	o, err := s.orderRepo.GetByID(orderID)
	if err != nil {
		return nil, err
	}

	if requesterRole != "owner" && o.PayerEmail != requesterEmail {
		return nil, ErrForbidden
	}

	return o, nil
}

func generateOrderID() string {
	return fmt.Sprintf("ORD-%d-%s", time.Now().Unix(), randomString(4))
}

func randomString(n int) string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = chars[rand.Intn(len(chars))]
	}
	return string(b)
}

func (s *Service) ProcessWebhook(payload []byte, callbackToken string) error {
	result, err := s.provider.VerifyCallback(payload, callbackToken)
	if err != nil {
		return err
	}

	if err := s.orderRepo.UpdatePaymentStatus(result.ExternalID, PaymentStatus(result.Status)); err != nil {
		return fmt.Errorf("failed to update order payment status: %w", err)
	}

	return nil
}