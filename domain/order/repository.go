package order

import (
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("order not found")

type Repository interface {
	Create(o *Order) error
	GetByID(orderID string) (*Order, error)
	UpdateInvoiceURL(orderID, invoiceURL string) error
	UpdatePaymentStatus(orderID string, status PaymentStatus) error
}

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) Create(o *Order) error {
	return r.db.QueryRow(`
		INSERT INTO orders (
			order_id, product_id, product_name, unit_price, qty, subtotal,
			payer_email, full_name, phone_number, shipping_address, city, postal_code,
			payment_status, fulfillment_status
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
		RETURNING created_at, updated_at
	`,
		o.OrderID, o.ProductID, o.ProductName, o.UnitPrice, o.Qty, o.Subtotal,
		o.PayerEmail, o.FullName, o.PhoneNumber, o.ShippingAddress, o.City, o.PostalCode,
		o.PaymentStatus, o.FulfillmentStatus,
	).Scan(&o.CreatedAt, &o.UpdatedAt)
}

func (r *postgresRepository) GetByID(orderID string) (*Order, error) {
	row := r.db.QueryRow(`
		SELECT order_id, product_id, product_name, unit_price, qty, subtotal,
			payer_email, full_name, phone_number, shipping_address, city, postal_code,
			payment_status, fulfillment_status, invoice_url, paid_at, created_at, updated_at
		FROM orders WHERE order_id = $1
	`, orderID)

	var o Order
	if err := row.Scan(
		&o.OrderID, &o.ProductID, &o.ProductName, &o.UnitPrice, &o.Qty, &o.Subtotal,
		&o.PayerEmail, &o.FullName, &o.PhoneNumber, &o.ShippingAddress, &o.City, &o.PostalCode,
		&o.PaymentStatus, &o.FulfillmentStatus, &o.InvoiceURL, &o.PaidAt, &o.CreatedAt, &o.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &o, nil
}

func (r *postgresRepository) UpdateInvoiceURL(orderID, invoiceURL string) error {
	_, err := r.db.Exec(`UPDATE orders SET invoice_url = $1, updated_at = CURRENT_TIMESTAMP WHERE order_id = $2`, invoiceURL, orderID)
	return err
}

func (r *postgresRepository) UpdatePaymentStatus(orderID string, status PaymentStatus) error {
	result, err := r.db.Exec(`
		UPDATE orders
		SET payment_status = $1,
			paid_at = CASE WHEN $1 = 'paid' AND paid_at IS NULL THEN CURRENT_TIMESTAMP ELSE paid_at END,
			updated_at = CURRENT_TIMESTAMP
		WHERE order_id = $2
		  AND (payment_status = 'pending' OR payment_status = $1)
	`, status, orderID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		// Order gak ketemu, ATAU emang sengaja di-skip guard-nya (idempotent retry /
		// anti-regresi dari status final ke status lain). Bedain dua kasus ini.
		if _, err := r.GetByID(orderID); err != nil {
			return err // ErrNotFound kalau order beneran gak ada
		}
		// Order ada, update-nya di-skip - itu perilaku yang diharapkan, bukan error.
	}
	return nil
}