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

type createOrderItemRequest struct {
	ProductID string `json:"product_id"`
	Qty       int    `json:"qty"`
}

type createOrderRequest struct {
	Items           []createOrderItemRequest `json:"items"`
	FullName        string                   `json:"full_name"`
	PhoneNumber     string                   `json:"phone_number"`
	ShippingAddress string                   `json:"shipping_address"`
	City            string                   `json:"city"`
	PostalCode      string                   `json:"postal_code"`
}

func (h *Handler) CreateOrder(c echo.Context) error {
	var req createOrderRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid request body"})
	}
	if len(req.Items) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "items must not be empty"})
	}

	items := make([]ItemInput, 0, len(req.Items))
	for _, it := range req.Items {
		productID, err := strconv.ParseInt(it.ProductID, 10, 64)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid product_id"})
		}
		if it.Qty < 1 {
			return c.JSON(http.StatusBadRequest, map[string]string{"message": "qty must be at least 1"})
		}
		items = append(items, ItemInput{ProductID: productID, Qty: it.Qty})
	}

	payerEmail, _ := c.Get("user_email").(string)

	o, err := h.service.CreateOrder(CreateOrderInput{
		Items: items, PayerEmail: payerEmail, FullName: req.FullName, PhoneNumber: req.PhoneNumber,
		ShippingAddress: req.ShippingAddress, City: req.City, PostalCode: req.PostalCode,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrProductNotFound):
			return c.JSON(http.StatusNotFound, map[string]string{"message": "product not found"})
		case errors.Is(err, ErrInsufficientStock):
			return c.JSON(http.StatusConflict, map[string]string{"message": "insufficient stock"})
		case errors.Is(err, ErrEmptyItems):
			return c.JSON(http.StatusBadRequest, map[string]string{"message": "items must not be empty"})
		default:
			return c.JSON(http.StatusBadGateway, map[string]string{"message": "failed to create payment invoice, please retry"})
		}
	}

	return c.JSON(http.StatusCreated, map[string]string{"order_id": o.OrderID, "invoice_url": *o.InvoiceURL})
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

	items := make([]map[string]interface{}, 0, len(o.Items))
	for _, it := range o.Items {
		items = append(items, map[string]interface{}{"name": it.ProductName, "price": it.UnitPrice, "qty": it.Qty, "subtotal": it.Subtotal})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"order_id": o.OrderID, "payment_status": o.PaymentStatus,
		"order_summary": map[string]interface{}{
			"items": items,
			"shipping_info": map[string]interface{}{
				"email": o.PayerEmail, "full_name": o.FullName, "phone_number": o.PhoneNumber,
				"shipping_address": o.ShippingAddress, "city": o.City, "postal_code": o.PostalCode,
			},
		},
	})
}

// GET /admin/orders - role owner (SKA-69)
func (h *Handler) ListAdminOrders(c echo.Context) error {
	orders, err := h.service.ListAllOrders()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "internal error"})
	}

	items := make([]map[string]interface{}, 0, len(orders))
	for _, o := range orders {
		items = append(items, adminOrderListItemJSON(o))
	}
	return c.JSON(http.StatusOK, items)
}

type updateOrderStatusRequest struct {
	FulfillmentStatus string `json:"fulfillment_status"`
}

// PATCH /admin/orders/:order_id/status - role owner (SKA-69)
func (h *Handler) UpdateOrderStatus(c echo.Context) error {
	orderID := c.Param("order_id")

	var req updateOrderStatusRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid request body"})
	}

	o, err := h.service.UpdateFulfillmentStatus(orderID, FulfillmentStatus(req.FulfillmentStatus))
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidFulfillmentStat):
			return c.JSON(http.StatusBadRequest, map[string]string{"message": ErrInvalidFulfillmentStat.Error()})
		case errors.Is(err, ErrNotFound):
			return c.JSON(http.StatusNotFound, map[string]string{"message": "order not found"})
		default:
			return c.JSON(http.StatusInternalServerError, map[string]string{"message": "internal error"})
		}
	}
	return c.JSON(http.StatusOK, adminOrderListItemJSON(*o))
}

func adminOrderListItemJSON(o Order) map[string]interface{} {
	return map[string]interface{}{
		"order_id":           o.OrderID,
		"customer_name":      o.FullName,
		"total":              o.Total,
		"payment_status":     o.PaymentStatus,
		"fulfillment_status": o.FulfillmentStatus,
		"created_at":         o.CreatedAt,
	}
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