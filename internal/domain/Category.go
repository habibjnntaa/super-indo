package domain

import (
	"context"
	"database/sql"
	"superindo/internal/tools"
	"time"

	"github.com/google/uuid"
)

var (
	CategoryKey         = "categories"
	CategoryKeyPaginate = "pagination:categories"
)

type Category struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type FormCategory struct {
	ID        uuid.UUID `json:"-"`
	Name      string    `json:"name"`
	UpdatedAt time.Time `json:"-"`
}

func (u *Category) RowsScan(rows *sql.Rows) error {
	return rows.Scan(&u.ID, &u.Name)
}

func (u *Category) RowScan(rows *sql.Row) error {
	return rows.Scan(&u.ID, &u.Name)
}

type CategoryRepository interface {
	GetAll(ctx context.Context, pagination *tools.Pagination) ([]*Category, *tools.Pagination, error)
	GetDetail(ctx context.Context, ID uuid.UUID) (*Category, int, error)
	Create(ctx context.Context, form *FormCategory) error
	Update(ctx context.Context, form *FormCategory) error
	Delete(ctx context.Context, ID uuid.UUID) error
}

type CategoryService interface {
	GetAll(pagination *tools.Pagination, key string) ([]*Category, *tools.Pagination, int, error)
	GetDetail(ID uuid.UUID) (*Category, int, error)
	Create(form *FormCategory) (int, error)
	Update(form *FormCategory) (int, error)
	Delete(ID uuid.UUID) (int, error)
}
