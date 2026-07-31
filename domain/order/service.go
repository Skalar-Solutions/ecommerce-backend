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
	ErrProductNotFound        = errors.New("product not found")
	ErrInsufficientStock      = errors.New("insufficient stock")
	ErrForbidden              = errors.New("forbidden")
	ErrEmptyItems             = errors.New("order must have at least one item")
	ErrInvalidFulfillmentStat = errors.New("fulfillment_status must be one of pending|diproses|selesai")
)

type Service struct {
	orderRepo   Repository
	productRepo product.Repository
	provider    payment.Provider
}

func NewService(orderRepo Repository, productRepo product.Repository, provider payment.Provider) *Service {
	return &Service{orderRepo: orderRepo, productRepo: productRepo, provider: provider}
}

type ItemInput struct {
	ProductID int64
	Qty       int
}

type CreateOrderInput struct {
	Items           []ItemInput
	PayerEmail      string
	FullName        string
	PhoneNumber     string
	ShippingAddress string
	City            string
	PostalCode      string
}

func (s *Service) CreateOrder(input CreateOrderInput) (*Order, error) {
	if len(input.Items) == 0 {
		return nil, ErrEmptyItems
	}

	items := make([]Item, 0, len(input.Items))
	var total float64

	// Validasi SEMUA item dulu sebelum nulis apapun ke DB - kalau 1 aja stoknya
	// gak cukup, seluruh order gagal (all-or-nothing), bukan partial create.
	// Catatan: ini belum pake row locking, jadi race condition antar checkout
	// bersamaan pada produk stok tipis masih mungkin kejadian - acceptable buat
	// skala MVP sekarang, tapi worth diinget kalau traffic naik.
	for _, in := range input.Items {
		p, err := s.productRepo.GetByID(in.ProductID)
		if err != nil {
			if errors.Is(err, product.ErrNotFound) {
				return nil, ErrProductNotFound
			}
			return nil, err
		}
		if in.Qty > p.StockQty {
			return nil, ErrInsufficientStock
		}

		subtotal := p.Price * float64(in.Qty)
		items = append(items, Item{
			ProductID: p.ID, ProductName: p.Name, UnitPrice: p.Price,
			Qty: in.Qty, Subtotal: subtotal,
		})
		total += subtotal
	}

	o := &Order{
		OrderID: generateOrderID(), Items: items, Total: total,
		PayerEmail: input.PayerEmail, FullName: input.FullName, PhoneNumber: input.PhoneNumber,
		ShippingAddress: input.ShippingAddress, City: input.City, PostalCode: input.PostalCode,
		PaymentStatus: PaymentPending, FulfillmentStatus: FulfillmentPending,
	}

	if err := s.orderRepo.Create(o); err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	invoiceURL, err := s.provider.CreateInvoice(payment.CreateInvoiceRequest{
		ExternalID: o.OrderID, Amount: total, PayerEmail: o.PayerEmail,
		Description: fmt.Sprintf("Pembayaran %s (%d item)", o.OrderID, len(items)),
	})
	if err != nil {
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

// ListAllOrders (SKA-69) - GET /admin/orders, role owner, terbaru di atas.
func (s *Service) ListAllOrders() ([]Order, error) {
	return s.orderRepo.ListAll()
}

// UpdateFulfillmentStatus (SKA-69) - PATCH /admin/orders/:order_id/status.
// payment_status read-only di sini, cuma webhook yang boleh ubah itu.
func (s *Service) UpdateFulfillmentStatus(orderID string, status FulfillmentStatus) (*Order, error) {
	switch status {
	case FulfillmentPending, FulfillmentDiproses, FulfillmentSelesai:
	default:
		return nil, ErrInvalidFulfillmentStat
	}

	if err := s.orderRepo.UpdateFulfillmentStatus(orderID, status); err != nil {
		return nil, err
	}
	return s.orderRepo.GetByID(orderID)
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