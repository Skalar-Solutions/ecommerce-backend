package product

import "time"

type Product struct {
	ID          int64
	Name        string
	Price       float64
	Description string
	StockQty    int
	ImageURL    *string
	CreatedAt   time.Time
}
