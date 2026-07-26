package product

import (
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("product not found")

type Repository interface {
	GetByID(id int64) (*Product, error)
}

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) GetByID(id int64) (*Product, error) {
	row := r.db.QueryRow(`SELECT id, name, price, stock_qty FROM products WHERE id = $1`, id)
	var p Product
	if err := row.Scan(&p.ID, &p.Name, &p.Price, &p.StockQty); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}