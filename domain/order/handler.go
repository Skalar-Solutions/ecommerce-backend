package order

import (
	"errors"
	"net/http"
	"strconv"
	"io"

	"github.com/labstack/echo/v4"
	"satuklik-backend/domain/payment"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type createOrderRequest struct {
	ProductID       string `json:"product_id"`
	Qty             int    `json:"qty"`
	FullName        string `json:"full_name"`
	PhoneNumber     string `json:"phone_number"`
	ShippingAddress string `json:"shipping_address"`
	City            string `json:"city"`
	PostalCode      string `json:"postal_code"`
}

func (h *Handler) CreateOrder(c echo.Context) error {
	var req createOrderRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid request body"})
	}

	productID, err := strconv.ParseInt(req.ProductID, 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid product_id"})
	}
	if req.Qty < 1 {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "qty must be at least 1"})
	}

	payerEmail, _ := c.Get("user_email").(string)

	o, err := h.service.CreateOrder(CreateOrderInput{
		ProductID:       productID,
		Qty:             req.Qty,
		PayerEmail:      payerEmail,
		FullName:        req.FullName,
		PhoneNumber:     req.PhoneNumber,
		ShippingAddress: req.ShippingAddress,
		City:            req.City,
		PostalCode:      req.PostalCode,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrProductNotFound):
			return c.JSON(http.StatusNotFound, map[string]string{"message": "product not found"})
		case errors.Is(err, ErrInsufficientStock):
			return c.JSON(http.StatusConflict, map[string]string{"message": "insufficient stock"})
		default:
			return c.JSON(http.StatusBadGateway, map[string]string{"message": "failed to create payment invoice, please retry"})
		}
	}

	return c.JSON(http.StatusCreated, map[string]string{
		"order_id":    o.OrderID,
		"invoice_url": *o.InvoiceURL,
	})
}

func (h *Handler) GetOrder(c echo.Context) error {
	orderID := c.Param("order_id")
	requesterEmail, _ := c.Get("user_email").(string)
	requesterRole, _ := c.Get("user_role").(string)

	o, err := h.service.GetOrder(orderID, requesterEmail, requesterRole)
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			return c.JSON(http.StatusNotFound, map[string]string{"message": "order not found"})
		case errors.Is(err, ErrForbidden):
			return c.JSON(http.StatusForbidden, map[string]string{"message": "forbidden"})
		default:
			return c.JSON(http.StatusInternalServerError, map[string]string{"message": "internal error"})
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"order_id":       o.OrderID,
		"payment_status": o.PaymentStatus,
		"order_summary": map[string]interface{}{
			"items": []map[string]interface{}{
				{"name": o.ProductName, "price": o.UnitPrice, "qty": o.Qty, "subtotal": o.Subtotal},
			},
			"shipping_info": map[string]interface{}{
				"email": o.PayerEmail, "full_name": o.FullName, "phone_number": o.PhoneNumber,
				"shipping_address": o.ShippingAddress, "city": o.City, "postal_code": o.PostalCode,
			},
		},
	})
}

func (h *Handler) HandleXenditWebhook(c echo.Context) error {
	callbackToken := c.Request().Header.Get("X-CALLBACK-TOKEN")

	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "failed to read request body"})
	}

	if err := h.service.ProcessWebhook(body, callbackToken); err != nil {
		if errors.Is(err, payment.ErrInvalidCallbackToken) {
			return c.JSON(http.StatusUnauthorized, map[string]string{"message": "invalid callback token"})
		}
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "failed to process webhook"})
	}

	return c.NoContent(http.StatusOK)
}