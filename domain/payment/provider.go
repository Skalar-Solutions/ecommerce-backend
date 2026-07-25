package payment

// CreateInvoiceRequest data minimal buat bikin invoice — gateway-agnostic,
// gak nyebut istilah Xendit sama sekali di sini.
type CreateInvoiceRequest struct {
	ExternalID  string // dipetakan ke order_id
	Amount      float64
	PayerEmail  string
	Description string
}

// Provider adalah interface gateway-agnostic buat payment gateway. Domain
// order/payment logic manggil lewat interface ini, BUKAN import SDK Xendit
// langsung — biar provider lain bisa ditambah nanti tanpa refactor besar.
type Provider interface {
	CreateInvoice(req CreateInvoiceRequest) (invoiceURL string, err error)
	VerifyCallback(payload []byte, callbackToken string) (status string, err error)
}