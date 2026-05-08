package domain

import (
	"context"
	"database/sql"
	"superindo/internal/tools"
	"time"

	"github.com/google/uuid"
)

var (
	ProductKey         = "products"
	ProductKeyPaginate = "pagination:products"
)

type Products struct {
	ID        uuid.UUID `json:"id"`
	Category  Category  `json:"category"`
	Name      string    `json:"name"`
	Price     float64   `json:"price"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type FormProduct struct {
	ID           uuid.UUID `json:"-"`
	CategoryID   string    `json:"category_id"`
	Name         string    `json:"name"`
	Price        float64   `json:"price"`
	UpdatedAt    time.Time `json:"-"`
	CategoryUUID uuid.UUID `json:"-"`
}

func (u *Products) RowsScan(rows *sql.Rows) error {
	return rows.Scan(&u.ID, &u.Name, &u.Price, &u.CreatedAt, &u.UpdatedAt, &u.Category.ID, &u.Category.Name)
}

func (u *Products) RowScan(rows *sql.Row) error {
	return rows.Scan(&u.ID, &u.Name, &u.Price, &u.CreatedAt, &u.UpdatedAt, &u.Category.ID, &u.Category.Name)
}

type Sorting string

const (
	Asc  Sorting = "asc"
	Desc Sorting = "desc"
)

type SortingBy string

const (
	Name  SortingBy = "name"
	Price SortingBy = "price"
	Date  SortingBy = "date"
)

type FilterProduct struct {
	ID           uuid.UUID `json:"-"`
	CategoryUUID uuid.UUID `json:"-"`
	Search       string    `json:"search" form:"search"`
	CategoryID   string    `json:"category_id" form:"category_id"`
	Sorting      Sorting   `json:"sorting" form:"sorting" binding:"oneof=asc desc" swaggertype:"string" enums:"asc,desc" default:"desc"`
	SortingBy    SortingBy `json:"sorting_by" form:"sorting_by" binding:"oneof=name price date" swaggertype:"string" enums:"name,price,date" default:"name"`
}

type ProductRepository interface {
	GetAll(ctx context.Context, filter *FilterProduct, pagination *tools.Pagination) ([]*Products, *tools.Pagination, error)
	GetDetail(ctx context.Context, ID uuid.UUID) (*Products, int, error)
	Create(ctx context.Context, form *FormProduct) error
	Update(ctx context.Context, form *FormProduct) error
	Delete(ctx context.Context, ID uuid.UUID) error
}

type ProductService interface {
	GetAll(filter *FilterProduct, pagination *tools.Pagination, key string) ([]*Products, *tools.Pagination, int, error)
	GetDetail(ID uuid.UUID) (*Products, int, error)
	Create(form *FormProduct) (int, error)
	Update(form *FormProduct) (int, error)
	Delete(ID uuid.UUID) (int, error)
}
