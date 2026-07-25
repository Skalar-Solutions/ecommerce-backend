package order

import "time"

type PaymentStatus string
type FulfillmentStatus string

const (
	PaymentPending PaymentStatus = "pending"
	PaymentPaid    PaymentStatus = "paid"
	PaymentFailed  PaymentStatus = "failed"

	FulfillmentPending  FulfillmentStatus = "pending"
	FulfillmentDiproses FulfillmentStatus = "diproses"
	FulfillmentSelesai  FulfillmentStatus = "selesai"
)

type Order struct {
	OrderID           string
	ProductID         int64
	ProductName       string
	UnitPrice         float64
	Qty               int
	Subtotal          float64
	PayerEmail        string
	FullName          string
	PhoneNumber       string
	ShippingAddress   string
	City              string
	PostalCode        string
	PaymentStatus     PaymentStatus
	FulfillmentStatus FulfillmentStatus
	InvoiceURL        *string
	PaidAt            *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}