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
	ListAll() ([]Order, error)
	UpdateFulfillmentStatus(orderID string, status FulfillmentStatus) error
}

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) Create(o *Order) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := tx.QueryRow(`
		INSERT INTO orders (
			order_id, total, payer_email, full_name, phone_number,
			shipping_address, city, postal_code, payment_status, fulfillment_status
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING created_at, updated_at
	`,
		o.OrderID, o.Total, o.PayerEmail, o.FullName, o.PhoneNumber,
		o.ShippingAddress, o.City, o.PostalCode, o.PaymentStatus, o.FulfillmentStatus,
	).Scan(&o.CreatedAt, &o.UpdatedAt); err != nil {
		return err
	}

	for _, item := range o.Items {
		if _, err := tx.Exec(`
			INSERT INTO order_items (order_id, product_id, product_name, unit_price, qty, subtotal)
			VALUES ($1,$2,$3,$4,$5,$6)
		`, o.OrderID, item.ProductID, item.ProductName, item.UnitPrice, item.Qty, item.Subtotal); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *postgresRepository) GetByID(orderID string) (*Order, error) {
	var o Order
	row := r.db.QueryRow(`
		SELECT order_id, total, payer_email, full_name, phone_number, shipping_address,
			city, postal_code, payment_status, fulfillment_status, invoice_url, paid_at,
			created_at, updated_at
		FROM orders WHERE order_id = $1
	`, orderID)

	if err := row.Scan(
		&o.OrderID, &o.Total, &o.PayerEmail, &o.FullName, &o.PhoneNumber, &o.ShippingAddress,
		&o.City, &o.PostalCode, &o.PaymentStatus, &o.FulfillmentStatus, &o.InvoiceURL, &o.PaidAt,
		&o.CreatedAt, &o.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	rows, err := r.db.Query(`
		SELECT product_id, product_name, unit_price, qty, subtotal
		FROM order_items WHERE order_id = $1 ORDER BY id
	`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item Item
		if err := rows.Scan(&item.ProductID, &item.ProductName, &item.UnitPrice, &item.Qty, &item.Subtotal); err != nil {
			return nil, err
		}
		o.Items = append(o.Items, item)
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
		if _, err := r.GetByID(orderID); err != nil {
			return err
		}
	}
	return nil
}

// ListAll buat GET /admin/orders (SKA-69) - list order lintas customer, terbaru
// di atas. Sengaja nggak join order_items di sini karena AdminOrderListItem
// nggak butuh detail item, cuma ringkasan (order_id, customer_name, total, dst).
func (r *postgresRepository) ListAll() ([]Order, error) {
	rows, err := r.db.Query(`
		SELECT order_id, total, payer_email, full_name, phone_number, shipping_address,
			city, postal_code, payment_status, fulfillment_status, invoice_url, paid_at,
			created_at, updated_at
		FROM orders ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []Order
	for rows.Next() {
		var o Order
		if err := rows.Scan(
			&o.OrderID, &o.Total, &o.PayerEmail, &o.FullName, &o.PhoneNumber, &o.ShippingAddress,
			&o.City, &o.PostalCode, &o.PaymentStatus, &o.FulfillmentStatus, &o.InvoiceURL, &o.PaidAt,
			&o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

// UpdateFulfillmentStatus (SKA-69) - cuma ubah fulfillment_status, sengaja
// nggak nyentuh payment_status sama sekali (itu kolom terpisah, cuma diubah
// webhook Xendit). MVP nggak enforce urutan transisi (pending -> diproses ->
// selesai) - Owner bebas pilih status apapun dari dropdown, sesuai kontrak.
func (r *postgresRepository) UpdateFulfillmentStatus(orderID string, status FulfillmentStatus) error {
	result, err := r.db.Exec(`
		UPDATE orders SET fulfillment_status = $1, updated_at = CURRENT_TIMESTAMP
		WHERE order_id = $2
	`, status, orderID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}