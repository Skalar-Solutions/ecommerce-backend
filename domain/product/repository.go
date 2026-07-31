package product

import (
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("product not found")

type Repository interface {
	GetByID(id int64) (*Product, error)
	List() ([]Product, error)
	Create(p *Product) error
	Update(p *Product) error
	Delete(id int64) error
}

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) GetByID(id int64) (*Product, error) {
	row := r.db.QueryRow(`
		SELECT id, name, price, description, stock_qty, image_url, created_at
		FROM products WHERE id = $1
	`, id)
	var p Product
	if err := row.Scan(&p.ID, &p.Name, &p.Price, &p.Description, &p.StockQty, &p.ImageURL, &p.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *postgresRepository) List() ([]Product, error) {
	rows, err := r.db.Query(`
		SELECT id, name, price, description, stock_qty, image_url, created_at
		FROM products ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Description, &p.StockQty, &p.ImageURL, &p.CreatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

func (r *postgresRepository) Create(p *Product) error {
	return r.db.QueryRow(`
		INSERT INTO products (name, price, description, stock_qty, image_url)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`, p.Name, p.Price, p.Description, p.StockQty, p.ImageURL).Scan(&p.ID, &p.CreatedAt)
}

func (r *postgresRepository) Update(p *Product) error {
	result, err := r.db.Exec(`
		UPDATE products SET name = $1, price = $2, description = $3, stock_qty = $4, image_url = $5
		WHERE id = $6
	`, p.Name, p.Price, p.Description, p.StockQty, p.ImageURL, p.ID)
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

func (r *postgresRepository) Delete(id int64) error {
	result, err := r.db.Exec(`DELETE FROM products WHERE id = $1`, id)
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
