package product

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

// placeholderImageURL dipakai kalau produk gak punya image_url (nullable di DB) -
// sesuai catatan docs/satuklik-api.yml: "Null/kosong = pakai placeholder default
// di sisi customer."
const placeholderImageURL = "https://placehold.co/400x400?text=No+Image"

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func imageOrPlaceholder(imageURL *string) string {
	if imageURL != nil && *imageURL != "" {
		return *imageURL
	}
	return placeholderImageURL
}

// GET /products - customer, publik, tanpa login
func (h *Handler) ListPublic(c echo.Context) error {
	products, err := h.service.List()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "internal error"})
	}

	items := make([]map[string]interface{}, 0, len(products))
	for _, p := range products {
		items = append(items, map[string]interface{}{
			"product_id":    strconv.FormatInt(p.ID, 10),
			"thumbnail_url": imageOrPlaceholder(p.ImageURL),
			"name":          p.Name,
			"price":         p.Price,
		})
	}
	return c.JSON(http.StatusOK, items)
}

// GET /products/:product_id - customer, publik, tanpa login
func (h *Handler) GetPublic(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("product_id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"message": "product not found"})
	}

	p, err := h.service.Get(id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"message": "product not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "internal error"})
	}

	// Kontrak minta "images" array (galeri foto), tapi schema DB (SKA-12) cuma
	// simpen 1 image_url per produk - dibungkus jadi array 1 elemen di sini
	// biar bentuk response tetep sesuai kontrak tanpa perlu ubah schema buat MVP.
	return c.JSON(http.StatusOK, map[string]interface{}{
		"product_id":  strconv.FormatInt(p.ID, 10),
		"images":      []string{imageOrPlaceholder(p.ImageURL)},
		"name":        p.Name,
		"price":       p.Price,
		"description": p.Description,
		"stock_qty":   p.StockQty,
	})
}

// GET /admin/products - role owner, field lengkap buat prefill form Edit
func (h *Handler) ListAdmin(c echo.Context) error {
	products, err := h.service.List()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "internal error"})
	}

	items := make([]map[string]interface{}, 0, len(products))
	for _, p := range products {
		items = append(items, adminProductJSON(p))
	}
	return c.JSON(http.StatusOK, items)
}

type writeProductRequest struct {
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	Description string  `json:"description"`
	StockQty    int     `json:"stock_qty"`
	ImageURL    *string `json:"image_url"`
}

// POST /admin/products - role owner
func (h *Handler) Create(c echo.Context) error {
	var req writeProductRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid request body"})
	}

	p, err := h.service.Create(WriteInput{
		Name: req.Name, Price: req.Price, Description: req.Description,
		StockQty: req.StockQty, ImageURL: req.ImageURL,
	})
	if err != nil {
		return writeErrorResponse(c, err)
	}
	return c.JSON(http.StatusCreated, adminProductJSON(*p))
}

// PUT /admin/products/:product_id - role owner
func (h *Handler) Update(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("product_id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"message": "product not found"})
	}

	var req writeProductRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid request body"})
	}

	p, err := h.service.Update(id, WriteInput{
		Name: req.Name, Price: req.Price, Description: req.Description,
		StockQty: req.StockQty, ImageURL: req.ImageURL,
	})
	if err != nil {
		return writeErrorResponse(c, err)
	}
	return c.JSON(http.StatusOK, adminProductJSON(*p))
}

// DELETE /admin/products/:product_id - role owner, hard delete
func (h *Handler) Delete(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("product_id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"message": "product not found"})
	}

	if err := h.service.Delete(id); err != nil {
		return writeErrorResponse(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

func adminProductJSON(p Product) map[string]interface{} {
	var imageURL interface{}
	if p.ImageURL != nil {
		imageURL = *p.ImageURL
	}
	return map[string]interface{}{
		"product_id":  strconv.FormatInt(p.ID, 10),
		"name":        p.Name,
		"price":       p.Price,
		"description": p.Description,
		"stock_qty":   p.StockQty,
		"image_url":   imageURL,
	}
}

func writeErrorResponse(c echo.Context, err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return c.JSON(http.StatusNotFound, map[string]string{"message": "product not found"})
	case errors.Is(err, ErrInvalidImageURL):
		return c.JSON(http.StatusBadRequest, map[string]string{"message": ErrInvalidImageURL.Error()})
	case errors.Is(err, ErrValidation):
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid product data"})
	default:
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "internal error"})
	}
}
